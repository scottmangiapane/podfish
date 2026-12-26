package io.github.scottmangiapane.podfish.downloader

import android.content.Context
import java.io.File

private const val AUDIO = ".audio"

/** Kept out of Android's backups, which stop working for the whole app once it uses more than 25 MB. */
class DownloadFiles(context: Context) {
  private val folder = File(context.noBackupFilesDir, "downloads").apply { mkdirs() }

  fun audio(id: String) = file(id, AUDIO)
  fun partial(id: String) = file(id, ".partial")
  /** Says which version of the file the partial one belongs to. */
  fun version(id: String) = file(id, ".version")

  fun finishedIds(): List<String> =
    folder.list().orEmpty().filter { it.endsWith(AUDIO) }.map { it.removeSuffix(AUDIO) }

  fun delete(id: String) {
    deletePartial(id)
    audio(id).delete()
  }

  fun deletePartial(id: String) {
    partial(id).delete()
    version(id).delete()
  }

  private fun file(id: String, extension: String): File {
    // IDs come from the server, so make sure they can't point to other folders.
    require(id.matches(Regex("[A-Za-z0-9-]+"))) { "Invalid episode ID" }
    return File(folder, id + extension)
  }
}
