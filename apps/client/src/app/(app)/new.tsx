import { useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, SectionList, View } from "react-native";

import { useHideNew, useNewEpisodes, useSubscriptions } from "@/api/queries";
import type { TEpisode } from "@/api/types";
import CoverRow from "@/components/CoverRow";
import Icon from "@/components/Icon";
import IconButton from "@/components/IconButton";
import LoadError from "@/components/LoadError";
import Message from "@/components/Message";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import TrackRow from "@/components/TrackRow";
import { groupByDay } from "@/newEpisodes";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { useColors, useIsWide } from "@/theme";

export default function New() {
  const colors = useColors();
  const isWide = useIsWide();
  const saved = progress.use((state) => state.episodes);
  const currentId = playback.use((state) => state.track?.id);
  const { data: episodes, error, isRefetching, refetch } = useNewEpisodes();
  const [choosing, setChoosing] = useState(false);

  // Something you've just started stays put, instead of moving the list under your finger.
  const unstarted = episodes?.filter(({ episode_id: id }) =>
    id === currentId || !saved[id] || (saved[id].position === 0 && !saved[id].played));

  return (
    <View style={{ flex: 1 }}>
      <PageHeader
        actions={<IconButton icon="filter-list" label="Choose which podcasts show up here" onPress={() => setChoosing(true)} />}
        title="New episodes"
      />
      <OfflineBar />
      {!unstarted && !error && <ActivityIndicator color={colors.accent} style={{ marginTop: 40 }} />}
      {!unstarted && error && (
        <View style={{ padding: isWide ? 36 : 20 }}><LoadError error={error} onRetry={() => void refetch()} /></View>
      )}
      {unstarted && (
        <SectionList
          contentContainerStyle={{ padding: isWide ? 36 : 20, paddingTop: 4 }}
          keyExtractor={([episode]) => episode.episode_id}
          ListEmptyComponent={<Text color="dim">{"You're all caught up. Episodes from the last two weeks show up here."}</Text>}
          onRefresh={() => void refetch()}
          refreshing={isRefetching}
          renderItem={({ item }) => item.length === 1 ? <TrackRow track={toTrack(item[0])} /> : <GroupRow episodes={item} />}
          renderSectionFooter={() => <View style={{ height: 14 }} />}
          renderSectionHeader={({ section }) => <Text color="dim" role="heading" weight="bold">{section.title}</Text>}
          sections={groupByDay(unstarted)}
          stickySectionHeadersEnabled={false}
        />
      )}
      {choosing && <PodcastChooser onClose={() => setChoosing(false)} />}
    </View>
  );
}

function GroupRow({ episodes }: { episodes: TEpisode[] }) {
  const router = useRouter();
  const { podcast_id, podcast_image_url, podcast_title } = episodes[0];
  const title = `${episodes.length} new episodes`;
  return (
    <CoverRow
      artworkUrl={podcast_image_url}
      coverPath={`/subscriptions/${podcast_id}/cover`}
      label={`${title} from ${podcast_title}`}
      onPress={() => router.push({ pathname: "/podcasts/[id]", params: { id: podcast_id } })}
      podcastTitle={podcast_title}
      subtitle={podcast_title}
      title={title}
    >
      <View style={{ alignItems: "center", width: 44 }}><Icon color="dim" name="chevron-right" /></View>
    </CoverRow>
  );
}

function PodcastChooser({ onClose }: { onClose: () => void }) {
  const { data: podcasts = [] } = useSubscriptions();
  const { error, mutate } = useHideNew();
  return (
    <Sheet onClose={onClose} title="Show new episodes from">
      <View style={{ paddingHorizontal: 20 }}><Message error={error} /></View>
      {podcasts.map(({ hide_new, podcast_id, rss, title }) => (
        <SheetItem
          key={podcast_id}
          label={title || rss}
          onPress={() => mutate({ hide: !hide_new, id: podcast_id })}
          selected={!hide_new}
        />
      ))}
    </Sheet>
  );
}
