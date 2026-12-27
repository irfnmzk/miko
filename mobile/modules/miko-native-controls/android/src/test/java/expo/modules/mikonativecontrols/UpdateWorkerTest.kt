package expo.modules.mikonativecontrols

import kotlinx.coroutines.async
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import org.junit.Test
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class UpdateWorkerTest {
  @Test
  fun `runs update I O without blocking the module queue`() = runBlocking {
    val ioExecutor = Executors.newSingleThreadExecutor { Thread(it, "update-io") }
    val moduleExecutor = Executors.newSingleThreadExecutor { Thread(it, "module-queue") }
    val ioDispatcher = ioExecutor.asCoroutineDispatcher()
    val moduleDispatcher = moduleExecutor.asCoroutineDispatcher()
    val updateStarted = CountDownLatch(1)
    val finishUpdate = CountDownLatch(1)
    var updateThread = ""
    var statusThread = ""

    try {
      val update = async(moduleDispatcher) {
        UpdateWorker(ioDispatcher, moduleDispatcher).run(
          {
            updateThread = Thread.currentThread().name
            updateStarted.countDown()
            check(finishUpdate.await(5, TimeUnit.SECONDS))
            it(mapOf("phase" to "downloading", "progress" to 1))
          },
          { statusThread = Thread.currentThread().name },
        )
        Thread.currentThread().name
      }

      check(updateStarted.await(5, TimeUnit.SECONDS))
      val responsiveThread = withContext(moduleDispatcher) { Thread.currentThread().name }
      finishUpdate.countDown()
      val completionThread = update.await()

      check(updateThread.startsWith("update-io"))
      check(responsiveThread.startsWith("module-queue"))
      check(statusThread.startsWith("module-queue"))
      check(completionThread.startsWith("module-queue"))
    } finally {
      finishUpdate.countDown()
      ioDispatcher.close()
      moduleDispatcher.close()
      ioExecutor.shutdownNow()
      moduleExecutor.shutdownNow()
    }
  }
}
