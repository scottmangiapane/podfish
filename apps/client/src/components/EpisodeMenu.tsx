import { useState } from "react";

import type { TEpisode } from "@/api/types";
import IconButton from "@/components/IconButton";
import Sheet, { SheetItem } from "@/components/Sheet";
import { playback } from "@/player/playback";

interface TProps {
  episode: TEpisode;
  played: boolean;
}

export default function EpisodeMenu({ episode, played }: TProps) {
  const [open, setOpen] = useState(false);

  function togglePlayed() {
    playback.setPlayed(episode.episode_id, !played);
    setOpen(false);
  }

  return (
    <>
      <IconButton color="dim" icon="more-horiz" label={`Options for ${episode.title}`} onPress={() => setOpen(true)} />
      {open && (
        <Sheet onClose={() => setOpen(false)} title={episode.title}>
          <SheetItem
            icon={played ? "replay" : "check"}
            label={played ? "Mark as unplayed" : "Mark as played"}
            onPress={togglePlayed}
          />
        </Sheet>
      )}
    </>
  );
}
