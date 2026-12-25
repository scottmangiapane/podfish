package com.podcastapp.filesaver

import android.app.Activity
import android.content.Intent
import expo.modules.kotlin.Promise
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition

private const val SAVE_CODE = 7283

/** Asks where to save a file, then writes to it. */
class FileSaverModule : Module() {
  private class Pending(val content: String, val promise: Promise)

  private var pending: Pending? = null

  override fun definition() = ModuleDefinition {
    Name("FileSaver")

    /** Resolves to false if the user cancels. */
    AsyncFunction("save") { name: String, type: String, content: String, promise: Promise ->
      val intent = Intent(Intent.ACTION_CREATE_DOCUMENT)
        .addCategory(Intent.CATEGORY_OPENABLE)
        .setType(type)
        .putExtra(Intent.EXTRA_TITLE, name)
      appContext.throwingActivity.startActivityForResult(intent, SAVE_CODE)
      pending?.promise?.resolve(false)
      pending = Pending(content, promise)
    }

    OnActivityResult { _, (requestCode, resultCode, intent) ->
      if (requestCode != SAVE_CODE) return@OnActivityResult
      val (content, promise) = pending?.let { it.content to it.promise } ?: return@OnActivityResult
      pending = null
      val uri = intent?.data
      if (resultCode != Activity.RESULT_OK || uri == null) {
        promise.resolve(false)
        return@OnActivityResult
      }
      try {
        val output = appContext.throwingActivity.contentResolver.openOutputStream(uri, "wt")
        checkNotNull(output).use { it.write(content.toByteArray()) }
        promise.resolve(true)
      } catch (e: Exception) {
        promise.reject(CodedException("ERR_SAVE", "Couldn't save the file", e))
      }
    }
  }
}
