package io.github.scottmangiapane.podfish.headphones

import androidx.annotation.OptIn
import androidx.media3.common.ForwardingPlayer
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi

/** Skips within the episode when it's asked for the next or previous track. */
@OptIn(UnstableApi::class)
class SkippingPlayer(player: Player) : ForwardingPlayer(player) {
  override fun getAvailableCommands(): Player.Commands =
    super.getAvailableCommands().buildUpon().addAll(Player.COMMAND_SEEK_TO_NEXT, Player.COMMAND_SEEK_TO_PREVIOUS).build()

  override fun isCommandAvailable(command: Int) = availableCommands.contains(command)

  override fun seekToNext() = seekForward()

  override fun seekToPrevious() = seekBack()
}
