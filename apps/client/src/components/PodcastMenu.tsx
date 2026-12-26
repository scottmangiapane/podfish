import { useState } from "react";
import { View } from "react-native";

import { useSavePodcast } from "@/api/queries";
import type { TPodcast, TSaveMode } from "@/api/types";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import Sheet, { SheetItem } from "@/components/Sheet";

export default function PodcastMenu({ podcast }: { podcast: TPodcast }) {
  const [open, setOpen] = useState(false);
  const save = useSavePodcast();

  function close() {
    setOpen(false);
    save.reset();
  }

  return (
    <>
      <IconButton color="dim" icon="more-horiz" label={`Options for ${podcast.title}`} onPress={() => setOpen(true)} />
      {open && (
        <Sheet onClose={close} title={podcast.title}>
          <SaveModeItems
            mode={podcast.save_mode}
            onChoose={(mode) => save.mutate({ id: podcast.podcast_id, mode }, { onSuccess: close })}
          />
          {save.error && <View style={{ paddingHorizontal: 20 }}><Message error={save.error} /></View>}
        </Sheet>
      )}
    </>
  );
}

export function SaveModeItems({ mode, onChoose }: { mode: TSaveMode; onChoose: (mode: TSaveMode) => void }) {
  return (
    <>
      <SheetItem icon="cloud-queue" label="Save new episodes on server" onPress={() => onChoose("new")} selected={mode === "new"} />
      <SheetItem icon="cloud-done" label="Save all episodes on server" onPress={() => onChoose("all")} selected={mode === "all"} />
      <SheetItem icon="cloud-off" label="Don't save automatically" onPress={() => onChoose("off")} selected={mode === "off"} />
    </>
  );
}
