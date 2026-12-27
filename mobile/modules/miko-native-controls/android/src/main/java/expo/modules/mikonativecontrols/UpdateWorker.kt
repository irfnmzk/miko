package expo.modules.mikonativecontrols

import kotlinx.coroutines.withContext
import kotlin.coroutines.CoroutineContext

internal class UpdateWorker(
  private val ioContext: CoroutineContext,
  private val moduleContext: CoroutineContext,
) {
  suspend fun <T> run(
    work: suspend (suspend (Map<String, Any?>) -> Unit) -> T,
    sendStatus: (Map<String, Any?>) -> Unit,
  ): T = withContext(ioContext) {
    work { status ->
      withContext(moduleContext) {
        sendStatus(status)
      }
    }
  }
}
