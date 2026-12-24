import { useRouter } from "expo-router";

import Sheet, { SheetItem } from "@/components/Sheet";
import { playback } from "@/player/playback";
import type { TTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";

interface TProps {
  onClose: () => void;
  showLinks?: boolean;
  track: TTrack;
}

export default function EpisodeSheet({ onClose, showLinks = false, track }: TProps) {
  const router = useRouter();
  const isCurrent = playback.use((state) => state.track?.id === track.id);
  const played = progress.use((state) => state.episodes[track.id]?.played ?? false);
  const index = queue.use(({ tracks }) => tracks.findIndex(({ id }) => id === track.id));
  const isLast = queue.use(({ tracks }) => index >= 0 && index === tracks.length - 1);

  function choose(action: () => void) {
    return () => {
      onClose();
      action();
    };
  }

  return (
    <Sheet onClose={onClose} title={track.title}>
      {!isCurrent && (
        <>
          <SheetItem icon="play-arrow" label="Play now" onPress={choose(() => playback.playTrack(track))} />
          {index !== 0 && (
            <SheetItem icon="playlist-play" label="Play next" onPress={choose(() => queue.insert(track))} />
          )}
          {!isLast && (
            <SheetItem icon="playlist-add" label="Play last" onPress={choose(() => queue.playLast(track))} />
          )}
          {index >= 0 && (
            <SheetItem icon="playlist-remove" label="Remove from queue" onPress={choose(() => queue.remove(track.id))} />
          )}
        </>
      )}
      <SheetItem
        icon={played ? "replay" : "check"}
        label={played ? "Mark as unplayed" : "Mark as played"}
        onPress={choose(() => playback.setPlayed(track.id, !played))}
      />
      {showLinks && (
        <>
          <SheetItem
            icon="notes"
            label="Show notes"
            onPress={choose(() => router.push({ pathname: "/episodes/[id]", params: { id: track.id } }))}
          />
          <SheetItem
            icon="podcasts"
            label="Go to podcast"
            onPress={choose(() => router.push({ pathname: "/podcasts/[id]", params: { id: track.podcastId } }))}
          />
        </>
      )}
    </Sheet>
  );
}
