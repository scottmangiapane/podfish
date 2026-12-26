import { useLocalSearchParams, useRouter } from "expo-router";
import { useRef, useState } from "react";
import { ActivityIndicator, FlatList, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useEpisodes, useSubscription, useUnsubscribe } from "@/api/queries";
import type { TPodcast } from "@/api/types";
import BackButton from "@/components/BackButton";
import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import CoverHeader from "@/components/CoverHeader";
import EpisodeRow from "@/components/EpisodeRow";
import Message from "@/components/Message";
import Page from "@/components/Page";
import PodcastDescription from "@/components/PodcastDescription";
import Text from "@/components/Text";
import { usePageTitle } from "@/pageTitle";
import { useColors, useIsWide, usePagePadding } from "@/theme";

export default function Podcast() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const colors = useColors();
  const padding = usePagePadding();
  const { data: podcast, error } = useSubscription(id);
  const episodes = useEpisodes(podcast);
  const list = useRef<FlatList>(null);
  usePageTitle(podcast?.title || "Podcast");

  if (!podcast) {
    return error
      ? <Page backTo="/" title="Podcast"><Message error={error} /></Page>
      : <ActivityIndicator color={colors.accent} style={{ flex: 1 }} />;
  }
  return (
    <FlatList
      contentContainerStyle={{ paddingBottom: 24, paddingHorizontal: padding }}
      data={episodes.data?.pages.flat() ?? []}
      key={id}
      keyExtractor={(episode) => episode.episode_id}
      ListEmptyComponent={
        episodes.isPending ? <ActivityIndicator color={colors.accent} />
          : episodes.error ? <Message error={episodes.error} />
          : <Text color="dim">{podcast.last_sync_at ? "No episodes yet" : "Episodes will show up here soon"}</Text>
      }
      ListFooterComponent={episodes.isFetchingNextPage ? <ActivityIndicator color={colors.accent} /> : undefined}
      ListHeaderComponent={
        <PodcastHeader
          onCollapse={() => list.current?.scrollToOffset({ animated: false, offset: 0 })}
          podcast={podcast}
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

function PodcastHeader({ onCollapse, podcast }: { onCollapse: () => void; podcast: TPodcast }) {
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const router = useRouter();
  const unsubscribe = useUnsubscribe();
  const [confirming, setConfirming] = useState(false);
  const title = podcast.title || podcast.rss;

  function confirm() {
    setConfirming(false);
    unsubscribe.mutate(podcast.podcast_id, { onSuccess: () => router.dismissTo("/") });
  }

  return (
    <View style={{ gap: 20, paddingBottom: 20, paddingTop: insets.top + (isWide ? 24 : 8) }}>
      <BackButton onPress={() => router.dismissTo("/")} />
      <CoverHeader path={`/subscriptions/${podcast.podcast_id}/cover`} title={title} url={podcast.image_url}>
          <Text numberOfLines={4} role="heading" size={isWide ? 32 : 24} weight="bold">{title}</Text>
          {podcast.author !== "" && <Text color="accent" numberOfLines={2} weight="semibold">{podcast.author}</Text>}
      </CoverHeader>
      <PodcastDescription html={podcast.description} onCollapse={onCollapse} />
      {podcast.last_sync_error !== "" && <Message error={new Error(`Couldn't check for new episodes: ${podcast.last_sync_error}`)} />}
      <Message error={unsubscribe.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button icon="check" label="Subscribed" loading={unsubscribe.isPending} onPress={() => setConfirming(true)} variant="secondary" />
      </View>
      <Text role="heading" size={20} weight="bold">Episodes</Text>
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
