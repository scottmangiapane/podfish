package io.github.scottmangiapane.podfish.downloader

import android.content.Context
import androidx.work.Data
import androidx.work.Worker
import androidx.work.WorkerParameters
import androidx.work.workDataOf
import okhttp3.Call
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.util.concurrent.TimeUnit

private const val MAX_ATTEMPTS = 8
private const val OUR_VERSIONS = "\"podfish-"
private const val PROGRESS_INTERVAL_MS = 1000L
private const val SPARE_BYTES = 100L * 1024 * 1024 // Phones misbehave when their storage is full.

/**
 * Downloads one episode. Android may stop it at any time, such as when the connection drops
 * or after ten minutes, and runs it again later. It then continues from where it was.
 */
class DownloadWorker(context: Context, params: WorkerParameters) : Worker(context, params) {
  private val id = inputData.getString("id")!!
  private val urls = inputData.getStringArray("urls").orEmpty()
  private val authorizations = inputData.getStringArray("authorizations").orEmpty() // Only our own server gets one.
  private val files = DownloadFiles(context)
  private var received = 0L

  @Volatile private var call: Call? = null

  override fun doWork(): Result {
    if (files.audio(id).exists()) return Result.success()
    return try {
      downloadFromAny()
    } catch (_: IOException) {
      // Slow connections may need many attempts, which is fine as long as each one gets further.
      if (received == 0L && runAttemptCount >= MAX_ATTEMPTS) fail("unavailable") else Result.retry()
    }
  }

  private fun downloadFromAny(): Result {
    for (index in urls.indices) {
      val isLast = index == urls.lastIndex
      try {
        return download(urls[index], authorizations[index]) ?: if (isLast) break else continue
      } catch (error: IOException) {
        if (isLast || isStopped || received > 0) throw error
      } catch (_: IllegalArgumentException) {
        // The address is invalid.
      }
    }
    return fail("unavailable")
  }

  override fun onStopped() {
    call?.cancel()
  }

  /** Returns null if it isn't available there. */
  private fun download(url: String, authorization: String): Result? {
    val partial = files.partial(id)
    val version = files.version(id).takeIf { it.exists() }?.readText()
    // Podcasts can have different ads each time, so only continue if it's still the same file.
    val isSameSource = version != null && version.startsWith(OUR_VERSIONS) == authorization.isNotEmpty()
    val offset = if (isSameSource) partial.length() else 0

    val request = Request.Builder().url(url).header("Accept-Encoding", "identity")
    if (authorization.isNotEmpty()) request.header("Authorization", authorization)
    if (version != null && offset > 0) request.header("Range", "bytes=$offset-").header("If-Range", version)
    val call = client.newCall(request.build()).also { call = it }
    if (isStopped) return Result.retry()

    call.execute().use { response ->
      val continues = response.code == 206 && response.header("Content-Range").orEmpty().startsWith("bytes $offset-")
      if (response.code == 416 || (response.code == 206 && !continues)) {
        files.deletePartial(id)
        return Result.retry()
      }
      if (response.code == 408 || response.code == 429 || response.code >= 500) throw IOException("HTTP ${response.code}")
      if (!response.isSuccessful) return null
      // Hotel and airport Wi-Fi can answer with a sign-in page instead.
      if (response.header("Content-Type").orEmpty().startsWith("text/html")) throw IOException("Not audio")
      return save(response, partial, if (continues) offset else 0)
    }
  }

  private fun save(response: Response, partial: File, offset: Long): Result {
    val body = response.body ?: throw IOException("Empty response")
    val total = if (body.contentLength() >= 0) offset + body.contentLength() else 0
    if (total - offset + SPARE_BYTES > partial.parentFile!!.usableSpace) return fail("space")
    if (offset == 0L) {
      files.deletePartial(id)
      versionOf(response)?.let { files.version(id).writeText(it) }
    }

    var lastProgress = 0L
    body.byteStream().use { input ->
      FileOutputStream(partial, offset > 0).use { output ->
        val buffer = ByteArray(64 * 1024)
        while (true) {
          val count = input.read(buffer)
          if (count < 0) break
          if (isStopped) return Result.retry()
          output.write(buffer, 0, count)
          received += count
          val now = System.currentTimeMillis()
          if (now - lastProgress < PROGRESS_INTERVAL_MS) continue
          lastProgress = now
          setProgressAsync(progress(offset + received, total))
        }
        output.fd.sync()
      }
    }
    if (received == 0L && offset == 0L) throw IOException("Empty file")
    if (isStopped || !partial.renameTo(files.audio(id))) return Result.retry()
    files.deletePartial(id)
    return Result.success()
  }

  private fun fail(error: String): Result {
    files.deletePartial(id)
    return Result.failure(workDataOf("error" to error))
  }

  private fun versionOf(response: Response) =
    response.header("ETag")?.takeUnless { it.startsWith("W/") } ?: response.header("Last-Modified")

  private fun progress(received: Long, total: Long): Data = workDataOf("received" to received, "total" to total)

  private companion object {
    val client: OkHttpClient = OkHttpClient.Builder()
      .connectTimeout(30, TimeUnit.SECONDS)
      .readTimeout(60, TimeUnit.SECONDS)
      .build()
  }
}
