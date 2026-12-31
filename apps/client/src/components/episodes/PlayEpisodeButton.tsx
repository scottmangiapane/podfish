import IconButton from "@/components/IconButton";
import { playback } from "@/player/playback";
import type { TTrack } from "@/player/Player";

export default function PlayEpisodeButton({ track }: { track: TTrack }) {
  const isCurrent = playback.use((state) => state.track?.id === track.id);
  const isPlaying = playback.use((state) => isCurrent && state.playing);
  return (
    <IconButton
      background={isCurrent ? "accent" : "card"}
      color={isCurrent ? "onAccent" : "accent"}
      icon={isPlaying ? "pause" : "play-arrow"}
      label={`${isPlaying ? "Pause" : "Play"} ${track.title}`}
      onPress={() => isCurrent ? playback.toggle() : playback.playTrack(track)}
    />
  );
}
