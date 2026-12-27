package expo.modules.mikonativecontrols

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageInstaller
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.core.content.ContextCompat
import androidx.core.content.IntentCompat
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest

private const val statusEvent = "onUpdateStatus"
private const val timeoutMs = 30_000

class MikoUpdaterModule : Module() {
  private val updateScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

  private val context: Context
    get() = appContext.reactContext ?: throw CodedException("The app context is gone")

  private val statusAction: String
    get() = "${context.packageName}.UPDATE_STATUS"

  private val statusReceiver = object : BroadcastReceiver() {
    override fun onReceive(receiverContext: Context, intent: Intent) = handleInstallStatus(intent)
  }

  override fun definition() = ModuleDefinition {
    Name("MikoUpdater")
    Events(statusEvent)

    OnCreate {
      ContextCompat.registerReceiver(
        context,
        statusReceiver,
        IntentFilter(statusAction),
        ContextCompat.RECEIVER_NOT_EXPORTED,
      )
    }

    OnDestroy {
      updateScope.cancel()
      runCatching { context.unregisterReceiver(statusReceiver) }
    }

    Function("canInstall") {
      context.packageManager.canRequestPackageInstalls()
    }

    Function("openInstallSettings") {
      val intent = Intent(
        Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
        Uri.parse("package:${context.packageName}"),
      ).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
      context.startActivity(intent)
    }

    AsyncFunction("downloadAndInstall") Coroutine { url: String, sha256: String ->
      UpdateWorker(
        updateScope.coroutineContext,
        appContext.modulesQueue.coroutineContext,
      ).run(
        {
          val apk = download(url, it)
          verify(apk, sha256)
          install(apk, it)
        },
        { status -> sendEvent(statusEvent, status) },
      )
    }
  }

  private suspend fun download(
    url: String,
    sendStatus: suspend (Map<String, Any?>) -> Unit,
  ): File {
    val folder = File(context.cacheDir, "updates").apply { mkdirs() }
    val apk = File(folder, "miko-android.apk")
    val connection = URL(url).openConnection() as HttpURLConnection
    connection.connectTimeout = timeoutMs
    connection.readTimeout = timeoutMs
    try {
      if (connection.responseCode != HttpURLConnection.HTTP_OK) {
        throw IllegalStateException("Download failed: HTTP ${connection.responseCode}")
      }
      copyWithProgress(connection, apk, sendStatus)
    } finally {
      connection.disconnect()
    }
    return apk
  }

  private suspend fun copyWithProgress(
    connection: HttpURLConnection,
    apk: File,
    sendStatus: suspend (Map<String, Any?>) -> Unit,
  ) {
    val total = connection.contentLengthLong
    var copied = 0L
    var lastPercent = -1
    connection.inputStream.use { input ->
      apk.outputStream().use { output ->
        val buffer = ByteArray(64 * 1024)
        while (true) {
          val read = input.read(buffer)
          if (read < 0) break
          output.write(buffer, 0, read)
          copied += read
          val percent = if (total > 0) (copied * 100 / total).toInt() else 0
          if (percent != lastPercent) {
            lastPercent = percent
            sendStatus(mapOf("phase" to "downloading", "progress" to percent))
          }
        }
      }
    }
  }

  private fun verify(apk: File, expected: String) {
    val digest = MessageDigest.getInstance("SHA-256")
    apk.inputStream().use { input ->
      val buffer = ByteArray(64 * 1024)
      while (true) {
        val read = input.read(buffer)
        if (read < 0) break
        digest.update(buffer, 0, read)
      }
    }
    val actual = digest.digest().joinToString("") { "%02x".format(it) }
    if (!actual.equals(expected, ignoreCase = true)) {
      apk.delete()
      throw IllegalStateException("The download doesn't match the release checksum")
    }
  }

  private suspend fun install(
    apk: File,
    sendStatus: suspend (Map<String, Any?>) -> Unit,
  ) {
    sendStatus(mapOf("phase" to "installing"))
    val installer = context.packageManager.packageInstaller
    val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED)
    }
    val sessionId = installer.createSession(params)
    installer.openSession(sessionId).use { session ->
      session.openWrite("miko-android.apk", 0, apk.length()).use { output ->
        apk.inputStream().use { input -> input.copyTo(output) }
        session.fsync(output)
      }
      session.commit(statusSender(sessionId))
    }
  }

  private fun statusSender(sessionId: Int) = PendingIntent.getBroadcast(
    context,
    sessionId,
    Intent(statusAction).setPackage(context.packageName),
    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE,
  ).intentSender

  private fun handleInstallStatus(intent: Intent) {
    when (intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)) {
      PackageInstaller.STATUS_PENDING_USER_ACTION -> askToConfirm(intent)
      PackageInstaller.STATUS_SUCCESS -> sendEvent(statusEvent, mapOf("phase" to "installed"))
      PackageInstaller.STATUS_FAILURE_ABORTED -> sendEvent(statusEvent, mapOf("phase" to "cancelled"))
      else -> sendEvent(
        statusEvent,
        mapOf(
          "phase" to "failed",
          "message" to (intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE) ?: "The install failed"),
        ),
      )
    }
  }

  private fun askToConfirm(intent: Intent) {
    val confirm = IntentCompat.getParcelableExtra(intent, Intent.EXTRA_INTENT, Intent::class.java) ?: return
    val activity = appContext.currentActivity
    if (activity != null) {
      activity.startActivity(confirm)
      return
    }
    context.startActivity(confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
  }
}
