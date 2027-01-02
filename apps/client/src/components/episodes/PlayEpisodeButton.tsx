import IconButton from "@/components/IconButton";
import { useTrackPlayback } from "@/hooks/useTrackPlayback";
import type { TTrack } from "@/player/Player";

export default function PlayEpisodeButton({ track }: { track: TTrack }) {
  const { isCurrent, isPlaying, toggle } = useTrackPlayback(track);
  return (
    <IconButton
      background={isCurrent ? "accent" : "card"}
      color={isCurrent ? "onAccent" : "accent"}
      icon={isPlaying ? "pause" : "play-arrow"}
      label={`${isPlaying ? "Pause" : "Play"} ${track.title}`}
      onPress={toggle}
    />
  );
}
