import { useState } from "react";

import { useCheckFeed } from "@/api/podcasts";
import { useSavePodcast } from "@/api/saving";
import type { TPodcast } from "@/api/types";
import IconButton from "@/components/IconButton";
import CheckFeedItem from "@/components/podcasts/CheckFeedItem";
import SaveModeItems from "@/components/podcasts/SaveModeItems";
import Sheet, { SheetError } from "@/components/Sheet";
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
