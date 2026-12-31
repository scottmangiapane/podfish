package io.github.scottmangiapane.podfish.headphones

import androidx.annotation.OptIn
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import expo.modules.audio.AudioPlayer
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import kotlinx.coroutines.launch

/** Headphones can only ask for the next or previous track, and expo-audio doesn't let us choose what those do. */
@OptIn(UnstableApi::class)
class HeadphonesModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("Headphones")

    /** Makes them skip forward and back instead, as far as the lock screen's buttons do. */
    Function("useForSkipping") { audio: AudioPlayer ->
      appContext.mainQueue.launch {
        audio.player.addListener(object : Player.Listener {
          override fun onEvents(player: Player, events: Player.Events) {
            // expo-audio makes a new session whenever it goes on the lock screen. Queued, in case it's in the middle of that.
            appContext.mainQueue.launch { update(audio) }
          }
        })
      }
      return@Function
    }
  }

  private fun update(audio: AudioPlayer) {
    val session = audio.mediaSession
    if (audio.isActiveForLockScreen && session.player !is SkippingPlayer) session.player = SkippingPlayer(session.player)
  }
}
