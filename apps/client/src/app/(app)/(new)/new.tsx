import { useRef, useState } from "react";
import { SectionList, View } from "react-native";

import { useNewEpisodes } from "@/api/episodes";
import { useHideNew, useSubscriptions } from "@/api/podcasts";
import type { TEpisode } from "@/api/types";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastRow from "@/components/PodcastRow";
import Sheet, { SheetError, SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import TrackRow from "@/components/TrackRow";
import { groupByDay } from "@/newEpisodes";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { podcastName } from "@/podcasts";
import { useScrollToTop } from "@/scrollToTop";
import { usePagePadding } from "@/theme";
import { usePullToRefresh } from "@/usePullToRefresh";

export default function New() {
  const padding = usePagePadding();
  const saved = progress.use((state) => state.episodes);
  const currentId = playback.use((state) => state.track?.id);
  const query = useNewEpisodes();
  const pullToRefresh = usePullToRefresh(query.refetch);
  const [choosing, setChoosing] = useState(false);
  const list = useRef<SectionList>(null);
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
      <OfflineBar />
      {!unstarted && <View style={{ padding }}><LoadStatus hasOfflineBar query={query} /></View>}
      {unstarted && (
        <SectionList
          contentContainerStyle={{ padding, paddingTop: 8 }}
          keyExtractor={([episode]) => episode.episode_id}
          ListEmptyComponent={<Text color="dim">{"You're all caught up. Episodes from the last two weeks show up here."}</Text>}
          ref={list}
          renderItem={({ item }) => item.length === 1 ? <TrackRow track={toTrack(item[0])} /> : <GroupRow episodes={item} />}
          renderSectionFooter={() => <View style={{ height: 16 }} />}
          renderSectionHeader={({ section }) => <Text color="dim" role="heading" weight="semibold">{section.title}</Text>}
          sections={groupByDay(unstarted)}
          stickySectionHeadersEnabled={false}
          {...pullToRefresh}
        />
      )}
      {choosing && <PodcastChooser onClose={() => setChoosing(false)} />}
    </View>
  );
}

function GroupRow({ episodes }: { episodes: TEpisode[] }) {
  const { podcast_id, podcast_image_url, podcast_title } = episodes[0];
  const title = `${episodes.length} new episodes`;
  return (
    <PodcastRow
      id={podcast_id}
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
