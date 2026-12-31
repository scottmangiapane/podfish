import { useState } from "react";

import EpisodeSheet from "@/components/episodes/EpisodeSheet";
import IconButton from "@/components/IconButton";
import type { TTrack } from "@/player/Player";

export default function EpisodeMenu({ track }: { track: TTrack }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <IconButton color="dim" icon="more-horiz" label={`Options for ${track.title}`} onPress={() => setOpen(true)} />
      {open && <EpisodeSheet onClose={() => setOpen(false)} track={track} />}
    </>
  );
}
