import { playback } from "@/player/playback";
import type { TTrack } from "@/player/Player";

/** Whether an episode is the one in the player, and what its play button does. */
export function useTrackPlayback(track: TTrack) {
  const isCurrent = playback.use((state) => state.track?.id === track.id);
  const isPlaying = playback.use((state) => isCurrent && state.playing);

  function toggle() {
    if (isCurrent) playback.toggle();
    else playback.playTrack(track);
  }

  return { isCurrent, isPlaying, toggle };
}
