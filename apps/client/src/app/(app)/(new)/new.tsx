import { useRef, useState } from "react";
import { View, type SectionList } from "react-native";

import { useNewEpisodes } from "@/api/episodes";
import { useHideNew, useSubscriptions } from "@/api/podcasts";
import type { TEpisode } from "@/api/types";
import DayList from "@/components/episodes/DayList";
import TrackRow from "@/components/episodes/TrackRow";
import IconButton from "@/components/IconButton";
import { PageHeader } from "@/components/Page";
import PodcastRow from "@/components/podcasts/PodcastRow";
import Sheet, { SheetError, SheetItem } from "@/components/Sheet";
import { coverPaths } from "@/covers/coverSource";
import { useScrollToTop } from "@/hooks/useScrollToTop";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { groupByDay } from "@/podcasts/newEpisodes";
import { podcastName } from "@/podcasts/podcasts";

export default function New() {
  const saved = progress.use((state) => state.episodes);
  const currentId = playback.use((state) => state.track?.id);
  const query = useNewEpisodes();
  const [choosing, setChoosing] = useState(false);
  const list = useRef<SectionList<TEpisode[], { title: string }>>(null);
  useScrollToTop(list);

  // Something you've just started stays put, instead of moving the list under your finger.
  const unstarted = query.data?.filter(({ episode_id: id }) =>
    id === currentId || !saved[id] || (saved[id].position === 0 && !saved[id].played));

  return (
    <View style={{ flex: 1 }}>
      <PageHeader
        actions={<IconButton icon="filter-list" label="Choose which podcasts show up here" onPress={() => setChoosing(true)} />}
        title="New episodes"
      />
      <DayList
        days={unstarted && groupByDay(unstarted)}
        emptyText="You're all caught up. Episodes from the last two weeks show up here."
        getKey={([episode]) => episode.episode_id}
        query={query}
        ref={list}
        renderItem={(episodes) => episodes.length === 1 ? <TrackRow track={toTrack(episodes[0])} /> : <GroupRow episodes={episodes} />}
      />
      {choosing && <PodcastChooser onClose={() => setChoosing(false)} />}
    </View>
  );
}

function GroupRow({ episodes }: { episodes: TEpisode[] }) {
  const { podcast_id, podcast_image_url, podcast_title } = episodes[0];
  const title = `${episodes.length} new episodes`;
  return (
    <PodcastRow
      coverPath={coverPaths.podcast(podcast_id)}
      href={{ pathname: "/podcasts/[id]", params: { id: podcast_id } }}
      imageUrl={podcast_image_url}
      label={`${title} from ${podcast_title}`}
      podcastTitle={podcast_title}
      subtitle={podcast_title}
      title={title}
    />
  );
}

function PodcastChooser({ onClose }: { onClose: () => void }) {
  const { data: podcasts = [] } = useSubscriptions();
  const { error, mutate } = useHideNew();
  return (
    <Sheet onClose={onClose} title="Show new episodes from">
      <SheetError error={error} />
      {podcasts.map((podcast) => (
        <SheetItem
          key={podcast.podcast_id}
          label={podcastName(podcast)}
          onPress={() => mutate({ hide: !podcast.hide_new, id: podcast.podcast_id })}
          selected={!podcast.hide_new}
        />
      ))}
    </Sheet>
  );
}
