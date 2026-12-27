import { Link } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, FlatList, View } from "react-native";

import { useCanDiscover } from "@/api/discover";
import { useEpisodeSearch } from "@/api/episodes";
import { useSubscriptions } from "@/api/podcasts";
import type { TPodcast } from "@/api/types";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Icon from "@/components/Icon";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastRow from "@/components/PodcastRow";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import TrackRow from "@/components/TrackRow";
import { toTrack } from "@/player/Player";
import { filterPodcasts, podcastName } from "@/podcasts";
import { search } from "@/search";
import { useColors, useNavigation, usePagePadding } from "@/theme";
import { useSettled } from "@/useSettled";

const MAX_PODCASTS = 5; // Until all of them are asked for, so that episodes aren't too far down.
const MIN_LENGTH = 2; // A single letter would find nearly every episode.
const TYPING_MS = 300;

export default function Search() {
  const canDiscover = useCanDiscover();
  const colors = useColors();
  const hasSidebarSearch = useNavigation() === "sidebar";
  const padding = usePagePadding();
  const text = search.use((state) => state.text);
  const words = text.trim();
  const canSearchEpisodes = words.length >= MIN_LENGTH;
  const settledWords = useSettled(canSearchEpisodes ? words : "", TYPING_MS);
  const episodes = useEpisodeSearch(settledWords);
  const { data: allPodcasts = [] } = useSubscriptions();
  const podcasts = words ? filterPodcasts(allPodcasts, words) : [];
  const found = canSearchEpisodes && settledWords ? episodes.data?.pages.flat() : undefined;

  return (
    <View style={{ flex: 1 }}>
      <PageHeader backTo={hasSidebarSearch ? undefined : "/"} title="Search" />
      <OfflineBar />
      {!hasSidebarSearch && (
        <View style={{ paddingBottom: 16, paddingHorizontal: padding }}>
          <Field autoFocus label="Podcasts and episodes" onChangeText={search.setText} returnKeyType="search" value={text} />
        </View>
      )}
      <FlatList
        contentContainerStyle={{ padding, paddingTop: 8 }}
        data={found ?? []}
        keyboardDismissMode="on-drag"
        keyboardShouldPersistTaps="handled"
        keyExtractor={(episode) => episode.episode_id}
        ListEmptyComponent={
          !words ? <Text color="dim">Find podcasts you follow and their episodes by title.</Text>
            : !canSearchEpisodes ? undefined
            : !found ? <LoadStatus hasOfflineBar query={episodes} />
            : <Text color="dim">{podcasts.length > 0 ? "No matching episodes" : "No matches"}</Text>
        }
        ListFooterComponent={episodes.isFetchingNextPage ? <ActivityIndicator color={colors.accent} /> : undefined}
        ListHeaderComponent={
          <>
            {podcasts.length > 0 && <Podcasts key={words} podcasts={podcasts} />}
            {canDiscover && words !== "" && <SearchAll words={words} />}
            {canSearchEpisodes && (podcasts.length > 0 || Boolean(found?.length)) && (
              <Text color="dim" role="heading" weight="semibold">Episodes</Text>
            )}
          </>
        }
        onEndReached={() => {
          if (found && episodes.hasNextPage && !episodes.isFetching) void episodes.fetchNextPage();
        }}
        renderItem={({ item }) => <TrackRow date={item.published_at} track={toTrack(item)} />}
        style={{ flex: 1 }}
      />
    </View>
  );
}

/** Goes before the episodes, since there can be too many to scroll past. */
function SearchAll({ words }: { words: string }) {
  return (
    <Link asChild href={{ pathname: "/discover", params: { search: words } }}>
      <Touchable style={{ alignItems: "center", flexDirection: "row", gap: 12, marginBottom: 16, minHeight: 44 }}>
        <Icon color="accent" name="travel-explore" />
        <Text color="accent" numberOfLines={1} style={{ flexShrink: 1 }} weight="semibold">Search all podcasts for “{words}”</Text>
      </Touchable>
    </Link>
  );
}

function Podcasts({ podcasts }: { podcasts: TPodcast[] }) {
  const [showAll, setShowAll] = useState(false);
  const isShortened = !showAll && podcasts.length > MAX_PODCASTS;
  return (
    <View style={{ paddingBottom: 16 }}>
      <Text color="dim" role="heading" weight="semibold">Podcasts</Text>
      {podcasts.slice(0, isShortened ? MAX_PODCASTS : undefined).map((podcast) => {
        const title = podcastName(podcast);
        return (
          <PodcastRow
            id={podcast.podcast_id}
            imageUrl={podcast.image_url}
            key={podcast.podcast_id}
            label={title}
            podcastTitle={title}
            subtitle={podcast.author}
            title={title}
          />
        );
      })}
      {isShortened && (
        <View style={{ alignItems: "flex-start" }}>
          <Button label={`Show all ${podcasts.length}`} onPress={() => setShowAll(true)} variant="secondary" />
        </View>
      )}
    </View>
  );
}
