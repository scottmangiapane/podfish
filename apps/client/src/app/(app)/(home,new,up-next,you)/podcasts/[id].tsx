import { useLocalSearchParams } from "expo-router";
import { useRef, useState } from "react";
import { ActivityIndicator, FlatList, View } from "react-native";

import { useEpisodes } from "@/api/episodes";
import { useSubscription, useUnsubscribe } from "@/api/podcasts";
import type { TPodcast } from "@/api/types";
import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import EpisodeRow from "@/components/episodes/EpisodeRow";
import Icon from "@/components/Icon";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import PodcastIntro from "@/components/podcasts/PodcastIntro";
import PodcastMenu from "@/components/podcasts/PodcastMenu";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { coverPaths } from "@/covers/coverSource";
import { formatCount } from "@/format";
import { useGoBack } from "@/hooks/useGoBack";
import { usePageTitle } from "@/hooks/usePageTitle";
import { usePagePadding, usePageTop } from "@/layout";
import { isOutdated, podcastName } from "@/podcasts/podcasts";
import { describeSchedule } from "@/podcasts/schedule";
import { useCanSave } from "@/session";
import { RADIUS, useColors } from "@/theme";

export default function Podcast() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const colors = useColors();
  const padding = usePagePadding();
  const query = useSubscription(id);
  const podcast = query.data;
  const [reversedId, setReversedId] = useState<string | null>(null); // This screen is reused for other podcasts.
  const isOldestFirst = reversedId === id;
  const episodes = useEpisodes(podcast, isOldestFirst);
  const newest = useEpisodes(podcast, false); // Already loaded, since it's the order that the page starts with.
  const list = useRef<FlatList>(null);
  usePageTitle(podcast?.title || "Podcast");

  if (!podcast) return <Page hasBack title="Podcast"><LoadStatus query={query} /></Page>;
  return (
    <FlatList
      contentContainerStyle={{ paddingBottom: 24, paddingHorizontal: padding }}
      data={episodes.data?.pages.flat() ?? []}
      key={id}
      keyExtractor={(episode) => episode.episode_id}
      ListEmptyComponent={
        !episodes.data ? <LoadStatus query={episodes} />
          : <Text color="dim">{podcast.last_sync_at ? "No episodes yet" : "Episodes will show up here soon."}</Text>
      }
      ListFooterComponent={episodes.isFetchingNextPage ? <ActivityIndicator color={colors.accent} /> : undefined}
      ListHeaderComponent={
        <PodcastHeader
          isOldestFirst={isOldestFirst}
          onCollapse={() => list.current?.scrollToOffset({ animated: false, offset: 0 })}
          onReverse={() => setReversedId(isOldestFirst ? null : id)}
          podcast={podcast}
          schedule={describeSchedule(newest.data?.pages[0].map((episode) => episode.published_at) ?? [])}
        />
      }
      onEndReached={() => {
        if (episodes.hasNextPage && !episodes.isFetching) void episodes.fetchNextPage();
      }}
      ref={list}
      renderItem={({ item }) => <EpisodeRow episode={item} />}
      style={{ flex: 1 }}
    />
  );
}

interface THeaderProps {
  isOldestFirst: boolean;
  onCollapse: () => void;
  onReverse: () => void;
  podcast: TPodcast;
  schedule: string;
}

function PodcastHeader({ isOldestFirst, onCollapse, onReverse, podcast, schedule }: THeaderProps) {
  const pageTop = usePageTop();
  const goBack = useGoBack();
  const canSave = useCanSave();
  const unsubscribe = useUnsubscribe();
  const [confirming, setConfirming] = useState(false);
  const title = podcastName(podcast);
  const order = isOldestFirst ? "Oldest first" : "Newest first";

  function confirm() {
    setConfirming(false);
    unsubscribe.mutate(podcast.podcast_id, { onSuccess: goBack });
  }

  return (
    <View style={{ gap: 20, paddingBottom: 20, paddingTop: pageTop }}>
      <PodcastIntro
        author={podcast.author}
        coverPath={coverPaths.podcast(podcast.podcast_id)}
        description={podcast.description}
        imageUrl={podcast.image_url}
        onCollapse={onCollapse}
        title={title}
      />
      {isOutdated(podcast) && <Message error={new Error(`Couldn't check for new episodes: ${podcast.last_sync_error}`)} />}
      {podcast.check_feed === false && <Text color="dim" size={14}>{"This podcast isn't checked for new episodes."}</Text>}
      <Message error={unsubscribe.error} />
      <View style={{ alignItems: "center", flexDirection: "row", gap: 8 }}>
        <Button icon="check" label="Subscribed" loading={unsubscribe.isPending} onPress={() => setConfirming(true)} variant="secondary" />
        {canSave && <PodcastMenu podcast={podcast} />}
      </View>
      <View style={{ alignItems: "center", flexDirection: "row", gap: 16 }}>
        <View style={{ flex: 1 }}>
          <Text role="heading" size={20} weight="bold">
            {podcast.episode_count ? formatCount(podcast.episode_count, "episode") : "Episodes"}
          </Text>
          {schedule !== "" && <Text color="dim" size={14}>New {schedule}</Text>}
        </View>
        <Touchable
          accessibilityLabel={`Sort episodes, ${order}`}
          accessibilityRole="button"
          onPress={onReverse}
          style={{
            alignItems: "center",
            borderRadius: RADIUS.small,
            flexDirection: "row",
            gap: 4,
            marginHorizontal: -8, // Makes room for the highlight.
            minHeight: 44,
            paddingHorizontal: 8,
          }}
        >
          <Icon color="dim" name="swap-vert" size={20} />
          <Text color="dim" weight="semibold">{order}</Text>
        </Touchable>
      </View>
      {confirming && (
        <ConfirmSheet
          icon="remove-circle-outline"
          label="Unsubscribe"
          onCancel={() => setConfirming(false)}
          onConfirm={confirm}
          title={`Unsubscribe from ${title}?`}
        />
      )}
    </View>
  );
}
