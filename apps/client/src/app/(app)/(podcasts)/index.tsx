import { useRouter } from "expo-router";
import { useState } from "react";
import { FlatList, View, type LayoutChangeEvent } from "react-native";

import { useSubscriptions } from "@/api/podcasts";
import Button from "@/components/Button";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastTile from "@/components/PodcastTile";
import Text from "@/components/Text";
import { search } from "@/search";
import { useIsWide, useNavigation, usePagePadding } from "@/theme";

export default function Podcasts() {
  const isWide = useIsWide();
  const hasSidebarSearch = useNavigation() === "sidebar";
  const router = useRouter();
  const query = useSubscriptions();
  const podcasts = query.data;
  const [width, setWidth] = useState(0);

  const gap = isWide ? 20 : 12;
  const padding = usePagePadding();
  const columns = Math.max(3, Math.floor((width - 2 * padding + gap) / (130 + gap)));
  const tileWidth = Math.floor((width - 2 * padding - gap * (columns - 1)) / columns);

  function measure(event: LayoutChangeEvent) {
    setWidth(event.nativeEvent.layout.width);
  }

  function openSearch() {
    search.setText("");
    router.push("/search");
  }

  const actions = hasSidebarSearch ? (
    <Button icon="add" label="Add podcast" onPress={() => router.push("/add")} />
  ) : (
    <>
      <IconButton icon="search" label="Search" onPress={openSearch} />
      <IconButton icon="add" label="Add a podcast" onPress={() => router.push("/add")} />
    </>
  );

  return (
    <View onLayout={measure} style={{ flex: 1 }}>
      <PageHeader actions={actions} title="Podcasts" />
      <OfflineBar />
      {!podcasts && <View style={{ padding }}><LoadStatus hasOfflineBar query={query} /></View>}
      {podcasts && width > 0 && (
        <FlatList
          columnWrapperStyle={{ gap }}
          contentContainerStyle={{ gap: 16, padding, paddingTop: 8 }}
          data={podcasts}
          key={columns}
          keyExtractor={(podcast) => podcast.podcast_id}
          ListEmptyComponent={
            <View style={{ alignItems: "flex-start", gap: 16 }}>
              <Text color="dim">Podcasts you add will show up here.</Text>
              <Button icon="add" label="Add your first podcast" onPress={() => router.push("/add")} />
            </View>
          }
          numColumns={columns}
          onRefresh={() => void query.refetch()}
          refreshing={query.isRefetching}
          renderItem={({ item }) => <PodcastTile podcast={item} width={tileWidth} />}
        />
      )}
    </View>
  );
}
