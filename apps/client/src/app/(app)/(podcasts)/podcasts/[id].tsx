import { useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, FlatList, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useEpisodes, useSubscription, useUnsubscribe } from "@/api/queries";
import type { TPodcast } from "@/api/types";
import Button from "@/components/Button";
import Cover from "@/components/Cover";
import EpisodeRow from "@/components/EpisodeRow";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { plainText } from "@/format";
import { usePageTitle } from "@/pageTitle";
import { useColors, useIsWide } from "@/theme";

export default function Podcast() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const colors = useColors();
  const isWide = useIsWide();
  const { data: podcast, error } = useSubscription(id);
  const episodes = useEpisodes(podcast);
  usePageTitle(podcast?.title || "Podcast");

  if (!podcast) {
    return error
      ? <Page backTo="/" title="Podcast"><Message error={error} /></Page>
      : <ActivityIndicator color={colors.accent} style={{ flex: 1 }} />;
  }
  return (
    <FlatList
      contentContainerStyle={{ paddingBottom: 24, paddingHorizontal: isWide ? 36 : 20 }}
      data={episodes.data?.pages.flat() ?? []}
      key={id}
      keyExtractor={(episode) => episode.episode_id}
      ListEmptyComponent={
        episodes.isPending ? <ActivityIndicator color={colors.accent} />
          : episodes.error ? <Message error={episodes.error} />
          : <Text color="dim">{podcast.last_sync_at ? "No episodes yet" : "Episodes will show up here soon"}</Text>
      }
      ListFooterComponent={episodes.isFetchingNextPage ? <ActivityIndicator color={colors.accent} /> : undefined}
      ListHeaderComponent={<PodcastHeader podcast={podcast} />}
      onEndReached={() => {
        if (episodes.hasNextPage && !episodes.isFetching) void episodes.fetchNextPage();
      }}
      renderItem={({ item }) => <EpisodeRow episode={item} />}
      style={{ flex: 1 }}
    />
  );
}

function PodcastHeader({ podcast }: { podcast: TPodcast }) {
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const router = useRouter();
  const unsubscribe = useUnsubscribe();
  const [confirming, setConfirming] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const title = podcast.title || podcast.rss;
  const description = plainText(podcast.description);

  function confirm() {
    setConfirming(false);
    unsubscribe.mutate(podcast.podcast_id, { onSuccess: () => router.dismissTo("/") });
  }

  return (
    <View style={{ gap: 16, paddingBottom: 20, paddingTop: insets.top + (isWide ? 32 : 8) }}>
      {!isWide && (
        <View style={{ marginLeft: -12 }}>
          <IconButton icon="arrow-back" label="Back" onPress={() => router.dismissTo("/")} />
        </View>
      )}
      <View style={{ alignItems: "center", flexDirection: "row", gap: isWide ? 30 : 16 }}>
        <Cover path={`/subscriptions/${podcast.podcast_id}/cover`} radius={14} size={isWide ? 200 : 112} title={title} url={podcast.image_url} />
        <View style={{ flex: 1, gap: 4 }}>
          <Text numberOfLines={4} role="heading" size={isWide ? 40 : 24} weight="bold">{title}</Text>
          {podcast.author !== "" && <Text color="accent" numberOfLines={2} size={16} weight="semibold">{podcast.author}</Text>}
        </View>
      </View>
      {description !== "" && (
        <Text
          accessibilityHint={expanded ? undefined : "Shows the full description"}
          color="dim"
          numberOfLines={expanded ? undefined : 3}
          onPress={() => setExpanded(!expanded)}
          style={{ maxWidth: 720 }}
        >
          {description}
        </Text>
      )}
      {podcast.last_sync_error !== "" && <Message error={new Error(`Couldn't check for new episodes: ${podcast.last_sync_error}`)} />}
      <Message error={unsubscribe.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button icon="check" label="Subscribed" loading={unsubscribe.isPending} onPress={() => setConfirming(true)} variant="secondary" />
      </View>
      <Text role="heading" size={20} weight="bold">Episodes</Text>
      {confirming && (
        <Sheet onClose={() => setConfirming(false)} title={`Unsubscribe from ${title}?`}>
          <SheetItem color="danger" icon="remove-circle-outline" label="Unsubscribe" onPress={confirm} />
          <SheetItem icon="close" label="Cancel" onPress={() => setConfirming(false)} />
        </Sheet>
      )}
    </View>
  );
}
