package io.github.scottmangiapane.podfish.downloader

import android.content.Context
import android.net.Uri
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.workDataOf
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import java.util.concurrent.TimeUnit

private const val TAG = "download"
private const val ID_PREFIX = "download:"

class Source : Record {
  @Field val headers: Map<String, String>? = null
  @Field val uri: String = ""
}

/** Downloads files by ID, even while the app is closed. */
class DownloaderModule : Module() {
  private val context: Context get() = appContext.reactContext ?: throw Exceptions.ReactContextLost()
  private val files get() = DownloadFiles(context)
  private val work get() = WorkManager.getInstance(context)

  override fun definition() = ModuleDefinition {
    Name("Downloader")

    Function("start") { id: String, sources: List<Source> ->
      val request = OneTimeWorkRequestBuilder<DownloadWorker>()
        .addTag(TAG)
        .addTag(ID_PREFIX + id)
        .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
        .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
        .setInputData(workDataOf(
          "authorizations" to sources.map { it.headers?.get("Authorization").orEmpty() }.toTypedArray(),
          "id" to id,
          "urls" to sources.map { it.uri }.toTypedArray(),
        ))
        .build()
      work.enqueueUniqueWork(ID_PREFIX + id, ExistingWorkPolicy.KEEP, request)
      return@Function
    }

    Function("remove") { id: String ->
      work.cancelUniqueWork(ID_PREFIX + id)
      files.delete(id)
    }

    /** The address of a finished download, or null. */
    Function("getUri") { id: String ->
      files.audio(id).takeIf { it.exists() }?.let { Uri.fromFile(it).toString() }
    }

    AsyncFunction("getAll") {
      // Read before the files, so that one finishing in between shows up in at least one of them.
      val infos = work.getWorkInfosByTag(TAG).get()
      val finished = files.finishedIds()
      finished.map { mapOf("id" to it, "received" to files.audio(it).length().toDouble(), "state" to "done") } +
        infos.mapNotNull(::describe).filter { it["id"] !in finished }
    }
  }

  private fun describe(info: WorkInfo): Map<String, Any?>? {
    val state = when (info.state) {
      WorkInfo.State.BLOCKED, WorkInfo.State.ENQUEUED -> "waiting"
      WorkInfo.State.RUNNING -> "downloading"
      WorkInfo.State.FAILED -> "failed"
      WorkInfo.State.CANCELLED, WorkInfo.State.SUCCEEDED -> return null
    }
    return mapOf(
      "error" to info.outputData.getString("error"),
      "id" to info.tags.first { it.startsWith(ID_PREFIX) }.removePrefix(ID_PREFIX),
      "received" to info.progress.getLong("received", 0).toDouble(),
      "state" to state,
      "total" to info.progress.getLong("total", 0).toDouble(),
    )
  }
}
