package io.github.scottmangiapane.podfish.appearance

import android.app.UiModeManager
import android.os.Build
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition

/** Android shows a screen while the app is loading, and remembers this to choose its color. */
class AppearanceModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("PodfishAppearance")

    Function("setAppearance") { appearance: String ->
      if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return@Function // It always matches the phone.
      val mode = when (appearance) {
        "dark" -> UiModeManager.MODE_NIGHT_YES
        "light" -> UiModeManager.MODE_NIGHT_NO
        else -> UiModeManager.MODE_NIGHT_AUTO // For apps, this matches the phone.
      }
      appContext.reactContext?.getSystemService(UiModeManager::class.java)?.setApplicationNightMode(mode)
    }
  }
}
