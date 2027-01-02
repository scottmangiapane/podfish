import { useRouter } from "expo-router";
import { useRef } from "react";
import { FlatList, View } from "react-native";

import { useCanDiscover } from "@/api/discover";
import { useSubscriptions } from "@/api/podcasts";
import Button from "@/components/Button";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastTile from "@/components/podcasts/PodcastTile";
import Text from "@/components/Text";
import { coverPaths } from "@/covers/coverSource";
import { useCoverGrid } from "@/hooks/useCoverGrid";
import { usePullToRefresh } from "@/hooks/usePullToRefresh";
import { useScrollToTop } from "@/hooks/useScrollToTop";
import { useNavigation, usePagePadding } from "@/layout";
import { podcastName } from "@/podcasts/podcasts";
import { search } from "@/search";

export default function Podcasts() {
  const addHref = useCanDiscover() ? "/discover" : "/add";
  const hasSidebarSearch = useNavigation() === "sidebar";
  const padding = usePagePadding();
  const router = useRouter();
  const query = useSubscriptions();
  const pullToRefresh = usePullToRefresh(query.refetch);
  const podcasts = query.data;
  const list = useRef<FlatList>(null);
  useScrollToTop(list);
  const { columns, gap, measure, tileWidth } = useCoverGrid();

  function openSearch() {
    search.setText("");
    router.push("/search");
  }

  const actions = hasSidebarSearch ? (
    <Button icon="add" label="Add podcast" onPress={() => router.push(addHref)} />
  ) : (
    <>
      <IconButton icon="search" label="Search" onPress={openSearch} />
      <IconButton icon="add" label="Add a podcast" onPress={() => router.push(addHref)} />
    </>
  );

  return (
    <View onLayout={measure} style={{ flex: 1 }}>
      <PageHeader actions={actions} title="Podcasts" />
      <OfflineBar />
      {!podcasts && <View style={{ padding }}><LoadStatus hasOfflineBar query={query} /></View>}
      {podcasts && tileWidth > 0 && (
        <FlatList
          columnWrapperStyle={{ gap }}
          contentContainerStyle={{ gap: 16, padding, paddingTop: 8 }}
          data={podcasts}
          key={columns}
          keyExtractor={(podcast) => podcast.podcast_id}
          ListEmptyComponent={
            <View style={{ alignItems: "flex-start", gap: 16 }}>
              <Text color="dim">Podcasts you add will show up here.</Text>
              <Button icon="add" label="Add your first podcast" onPress={() => router.push(addHref)} />
            </View>
          }
          numColumns={columns}
          ref={list}
          renderItem={({ item }) => (
            <PodcastTile
              coverPath={coverPaths.podcast(item.podcast_id)}
              href={{ pathname: "/podcasts/[id]", params: { id: item.podcast_id } }}
              imageUrl={item.image_url}
              title={podcastName(item)}
              width={tileWidth}
            />
          )}
          {...pullToRefresh}
        />
      )}
    </View>
  );
}
