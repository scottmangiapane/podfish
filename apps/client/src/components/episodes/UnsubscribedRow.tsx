import { useState } from "react";

import { useResubscribe } from "@/api/podcasts";
import type { TEpisode } from "@/api/types";
import CoverRow from "@/components/CoverRow";
import Sheet, { SheetError, SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { coverPaths } from "@/covers/coverSource";

/** An episode that can't be opened until someone subscribes to its podcast again. */
export default function UnsubscribedRow({ episode }: { episode: TEpisode }) {
  const { episode_id, image_url, podcast_id, podcast_image_url, podcast_title, title } = episode;
  const [open, setOpen] = useState(false);
  const { error, isPending, mutate, reset } = useResubscribe();

  function close() {
    setOpen(false);
    reset();
  }

  return (
    <>
      <CoverRow
        artworkUrl={image_url || podcast_image_url}
        coverPath={coverPaths.episode(episode_id)}
        label={`Options for ${title}`}
        onPress={() => setOpen(true)}
        podcastTitle={podcast_title}
        subtitle={`Not subscribed, ${podcast_title}`}
        title={title}
      />
      {open && (
        <Sheet onClose={close} title={title}>
          <Text color="dim" style={{ paddingBottom: 8, paddingHorizontal: 20 }}>
            {`Subscribe to ${podcast_title} again to open or play this episode.`}
          </Text>
          <SheetError error={error} />
          <SheetItem
            icon="add"
            label={isPending ? "Subscribing…" : "Subscribe"}
            onPress={() => !isPending && mutate(podcast_id, { onSuccess: close })}
          />
        </Sheet>
      )}
    </>
  );
}
