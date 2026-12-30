import { Redirect, useLocalSearchParams, useRouter, type Href } from "expo-router";
import { useState } from "react";
import { FlatList, View } from "react-native";

import { useCanDiscover, useDiscoverSearch, useTrending } from "@/api/discover";
import { useAddPodcast, useSubscriptions } from "@/api/podcasts";
import type { TFoundPodcast, TPodcast } from "@/api/types";
import Button from "@/components/Button";
import CategoryRow from "@/components/CategoryRow";
import CoverRow from "@/components/CoverRow";
import Field from "@/components/Field";
import Icon from "@/components/Icon";
import ImportPodcasts from "@/components/ImportPodcasts";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastTile from "@/components/PodcastTile";
import Text from "@/components/Text";
import { findSubscribed, isLink } from "@/discover";
import { usePagePadding } from "@/theme";
import { useCoverGrid } from "@/useCoverGrid";
import { usePullToRefresh } from "@/usePullToRefresh";
import { useSettled } from "@/useSettled";

const TYPING_MS = 500; // Longer than for our own search, since the directory limits how often we can ask.

export default function Discover() {
  const { search = "" } = useLocalSearchParams<{ search?: string }>();
  const padding = usePagePadding();
  const canDiscover = useCanDiscover();
  const [text, setText] = useState(search);
  const words = text.trim();

  if (canDiscover === false) return <Redirect href="/add" />;
  return (
    <View style={{ flex: 1 }}>
      <PageHeader hasBack title="Discover" />
      <OfflineBar />
      <View style={{ paddingBottom: 16, paddingHorizontal: padding }}>
        <Field
          label="Search all podcasts"
          onChangeText={setText}
          placeholder="Title, author, or RSS link"
          returnKeyType="search"
          value={text}
        />
      </View>
      {isLink(words) ? <AddLink rss={words} /> : words ? <Results words={words} /> : <Trending />}
    </View>
  );
}

function AddLink({ rss }: { rss: string }) {
  const padding = usePagePadding();
  const router = useRouter();
  const add = useAddPodcast();

  function submit() {
    add.mutate(rss, {
      onSuccess: (podcast) => router.replace({ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }),
    });
  }

  return (
    <View style={{ alignItems: "flex-start", gap: 16, paddingHorizontal: padding }}>
      <Text color="dim">That looks like an RSS link.</Text>
      <Button icon="add" label="Add this podcast" loading={add.isPending} onPress={submit} />
      <Message error={add.error} />
    </View>
  );
}

function Results({ words }: { words: string }) {
  const padding = usePagePadding();
  const router = useRouter();
  const settledWords = useSettled(words, TYPING_MS);
  const query = useDiscoverSearch(isLink(settledWords) ? "" : settledWords);
  const { data: subscriptions } = useSubscriptions();
  return (
    <FlatList
      contentContainerStyle={{ padding, paddingTop: 0 }}
      data={query.data ?? []}
      keyboardDismissMode="on-drag"
      keyboardShouldPersistTaps="handled"
      keyExtractor={(podcast) => String(podcast.id)}
      ListEmptyComponent={query.data ? <Text color="dim">No matches</Text> : <LoadStatus hasOfflineBar query={query} />}
      ListFooterComponent={<OtherWays />}
      renderItem={({ item }) => {
        const subscribed = findSubscribed(subscriptions, item.rss);
        return (
          <CoverRow
            artworkUrl={item.image_url}
            coverPath={coverPath(item)}
            label={item.title}
            mark={subscribed && <Icon color="accent" name="check" size={16} />}
            onPress={() => router.push(hrefFor(item, subscribed))}
            podcastTitle={item.title}
            subtitle={[subscribed && "Subscribed", item.author].filter(Boolean).join(", ")}
            title={item.title}
          >
            <View style={{ alignItems: "center", width: 44 }}><Icon color="dim" name="chevron-right" /></View>
          </CoverRow>
        );
      }}
      style={{ flex: 1 }}
    />
  );
}

function Trending() {
  const padding = usePagePadding();
  const { columns, gap, measure, tileWidth } = useCoverGrid();
  const [category, setCategory] = useState("");
  const query = useTrending(category);
  const pullToRefresh = usePullToRefresh(query.refetch);
  const { data: subscriptions } = useSubscriptions();
  return (
    <View onLayout={measure} style={{ flex: 1 }}>
      {tileWidth > 0 && (
        <FlatList
          columnWrapperStyle={{ gap }}
          contentContainerStyle={{ gap: 16, padding, paddingTop: 0 }}
          data={query.data ?? []}
          key={columns}
          keyboardDismissMode="on-drag"
          keyExtractor={(podcast) => String(podcast.id)}
          ListEmptyComponent={
            query.data ? <Text color="dim">Nothing is trending here right now.</Text> : <LoadStatus hasOfflineBar query={query} />
          }
          ListFooterComponent={<OtherWays />}
          ListHeaderComponent={
            <View style={{ gap: 16 }}>
              <CategoryRow onChange={setCategory} value={category} />
              <Text role="heading" size={20} weight="bold">Trending</Text>
            </View>
          }
          numColumns={columns}
          renderItem={({ item }) => (
            <PodcastTile
              coverPath={coverPath(item)}
              href={hrefFor(item, findSubscribed(subscriptions, item.rss))}
              imageUrl={item.image_url}
              title={item.title}
              width={tileWidth}
            />
          )}
          {...pullToRefresh}
        />
      )}
    </View>
  );
}

function OtherWays() {
  const router = useRouter();
  return (
    <View style={{ alignItems: "flex-start", gap: 12, marginTop: 24, maxWidth: 640 }}>
      <Text role="heading" size={20} weight="bold">Looking for something else?</Text>
      <Button icon="rss-feed" label="Add by RSS link" onPress={() => router.push("/add")} variant="secondary" />
      <Text role="heading" size={20} style={{ marginTop: 16 }} weight="bold">Moving from another app?</Text>
      <ImportPodcasts />
    </View>
  );
}

function coverPath({ cover_token }: TFoundPodcast) {
  return `/discover/covers/${cover_token}`;
}

function hrefFor({ id }: TFoundPodcast, subscribed: TPodcast | undefined): Href {
  return subscribed
    ? { pathname: "/podcasts/[id]", params: { id: subscribed.podcast_id } }
    : { pathname: "/discover/[id]", params: { id: String(id) } };
}
