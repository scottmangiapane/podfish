import { useLocalSearchParams, useRouter } from "expo-router";
import { useRef } from "react";
import { ScrollView, View, type ScrollViewInstance } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { usePodcastPreview } from "@/api/discover";
import { useAddPodcast, useSubscriptions } from "@/api/podcasts";
import type { TFoundPodcast, TPodcastPreview } from "@/api/types";
import Button from "@/components/Button";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import PodcastIntro from "@/components/PodcastIntro";
import Text from "@/components/Text";
import { findSubscribed } from "@/discover";
import { formatCount, formatDate, formatDuration } from "@/format";
import { usePageTitle } from "@/pageTitle";
import { useColors, useIsWide, usePagePadding } from "@/theme";

/** A podcast they may not be subscribed to. */
export default function PodcastPreview() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const padding = usePagePadding();
  const query = usePodcastPreview(id);
  const { data, podcast } = query;
  const scroll = useRef<ScrollViewInstance>(null);
  usePageTitle(podcast?.title || "Podcast");

  if (!podcast) return <Page backTo="/discover" title="Podcast"><LoadStatus query={query} /></Page>;
  return (
    <ScrollView
      contentContainerStyle={{ gap: 20, paddingBottom: 24, paddingHorizontal: padding, paddingTop: insets.top + (isWide ? 24 : 12) }}
      ref={scroll}
      style={{ flex: 1 }}
    >
      <PodcastIntro
        author={podcast.author}
        backTo="/discover"
        coverPath={`/discover/covers/${podcast.cover_token}`}
        description={data?.description ?? ""}
        imageUrl={podcast.image_url}
        onCollapse={() => scroll.current?.scrollTo({ animated: false, y: 0 })}
        title={podcast.title}
      />
      <SubscribeButton podcast={podcast} />
      {data ? <LatestEpisodes preview={data} /> : <LoadStatus query={query} />}
    </ScrollView>
  );
}

function SubscribeButton({ podcast }: { podcast: TFoundPodcast }) {
  const router = useRouter();
  const add = useAddPodcast();
  const { data: subscriptions } = useSubscriptions();
  const subscribed = findSubscribed(subscriptions, podcast.rss);

  function open(id: string) {
    router.replace({ pathname: "/podcasts/[id]", params: { id } });
  }

  return (
    <View style={{ alignItems: "flex-start", gap: 12 }}>
      {subscribed && !add.isPending ? (
        <Button icon="check" label="Subscribed" onPress={() => open(subscribed.podcast_id)} variant="secondary" />
      ) : (
        <Button
          icon="add"
          label="Subscribe"
          loading={add.isPending}
          onPress={() => add.mutate(podcast.rss, { onSuccess: ({ podcast_id }) => open(podcast_id) })}
        />
      )}
      <Message error={add.error} />
    </View>
  );
}

function LatestEpisodes({ preview }: { preview: TPodcastPreview }) {
  const colors = useColors();
  return (
    <View>
      <View style={{ gap: 4, paddingBottom: 16 }}>
        <Text role="heading" size={20} weight="bold">Latest episodes</Text>
        <Text color="dim">{formatCount(preview.episode_count, "episode")} in total. Subscribe to play them.</Text>
      </View>
      {preview.episodes.map(({ duration, published_at, title }, index) => (
        <View key={index} style={{ borderColor: colors.line, borderTopWidth: 1, gap: 4, paddingVertical: 12 }}>
          <Text numberOfLines={2} weight="semibold">{title}</Text>
          <Text color="dim" size={14}>
            {[published_at && formatDate(published_at), duration > 0 && formatDuration(duration)].filter(Boolean).join(" · ")}
          </Text>
        </View>
      ))}
    </View>
  );
}
