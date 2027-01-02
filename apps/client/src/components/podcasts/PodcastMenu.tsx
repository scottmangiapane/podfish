import { useState } from "react";

import { useCheckFeed } from "@/api/podcasts";
import { useSavePodcast } from "@/api/saving";
import type { TPodcast, TSaveMode } from "@/api/types";
import IconButton from "@/components/IconButton";
import Sheet, { SheetError, SheetItem } from "@/components/Sheet";
import { podcastName } from "@/podcasts/podcasts";
import { session } from "@/session";

export default function PodcastMenu({ podcast }: { podcast: TPodcast }) {
  const [open, setOpen] = useState(false);
  const isAdmin = session.use((state) => state.user?.is_admin);
  const checkFeed = useCheckFeed();
  const save = useSavePodcast();
  const title = podcastName(podcast);

  function close() {
    setOpen(false);
    checkFeed.reset();
    save.reset();
  }

  return (
    <>
      <IconButton color="dim" icon="more-horiz" label={`Options for ${title}`} onPress={() => setOpen(true)} />
      {open && (
        <Sheet onClose={close} title={title}>
          <SaveModeItems
            mode={podcast.save_mode}
            onChoose={(mode) => save.mutate({ id: podcast.podcast_id, mode }, { onSuccess: close })}
          />
          {isAdmin && podcast.rss !== "" && podcast.check_feed !== undefined && (
            <CheckFeedItem
              checked={podcast.check_feed}
              onChange={(check) => checkFeed.mutate({ check, id: podcast.podcast_id }, { onSuccess: close })}
            />
          )}
          <SheetError error={save.error ?? checkFeed.error} />
        </Sheet>
      )}
    </>
  );
}

/** For feeds that are gone, or that only say that a subscription has ended. */
export function CheckFeedItem({ checked, onChange }: { checked: boolean; onChange: (check: boolean) => void }) {
  return (
    <SheetItem
      icon={checked ? "sync-disabled" : "sync"}
      label={checked ? "Stop checking this feed" : "Check this feed again"}
      onPress={() => onChange(!checked)}
    />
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
