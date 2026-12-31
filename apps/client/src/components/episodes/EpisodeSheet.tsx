import { useRouter } from "expo-router";
import { useState } from "react";

import { useDeleteSavedEpisode } from "@/api/saving";
import ConfirmSheet from "@/components/ConfirmSheet";
import SaveItems from "@/components/episodes/SaveItems";
import Sheet, { SheetItem } from "@/components/Sheet";
import { downloads } from "@/player/downloads";
import { playback } from "@/player/playback";
import type { TTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";
import { useCanSave } from "@/session";

interface TProps {
  onClose: () => void;
  showLinks?: boolean;
  track: TTrack;
}

export default function EpisodeSheet({ onClose, showLinks = false, track }: TProps) {
  const router = useRouter();
  const canSave = useCanSave();
  const deleteSaved = useDeleteSavedEpisode();
  const [confirming, setConfirming] = useState(false);
  const isCurrent = playback.use((state) => state.track?.id === track.id);
  const download = downloads.use(({ items }) => items.find((item) => item.track.id === track.id)?.state);
  const played = progress.use((state) => state.episodes[track.id]?.played ?? false);
  const index = queue.use(({ tracks }) => tracks.findIndex(({ id }) => id === track.id));
  const isLast = queue.use(({ tracks }) => index >= 0 && index === tracks.length - 1);

  function choose(action: () => void) {
    return () => {
      onClose();
      action();
    };
  }

  if (confirming) {
    return (
      <ConfirmSheet
        error={deleteSaved.error}
        icon="delete-outline"
        label="Delete from server"
        message="If the podcast has removed this episode, you can't get it back."
        onCancel={onClose}
        onConfirm={() => deleteSaved.mutate(track.id, { onSuccess: onClose })}
        title={`Delete ${track.title} from the server?`}
      />
    );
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
      {downloads.isSupported && (!download || download === "failed") && (
        <SheetItem
          icon="download"
          label={download ? "Try downloading again" : "Download"}
          onPress={choose(() => downloads.start(track))}
        />
      )}
      {download && (
        <SheetItem
          icon={download === "done" ? "delete-outline" : "close"}
          label={download === "done" || download === "failed" ? "Remove download" : "Cancel download"}
          onPress={choose(() => downloads.remove(track.id))}
        />
      )}
      {canSave && <SaveItems onClose={onClose} onDelete={() => setConfirming(true)} track={track} />}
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
