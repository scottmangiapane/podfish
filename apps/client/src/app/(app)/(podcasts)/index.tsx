import { useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, FlatList, View, type LayoutChangeEvent } from "react-native";

import { useSubscriptions } from "@/api/queries";
import Button from "@/components/Button";
import Field from "@/components/Field";
import IconButton from "@/components/IconButton";
import LoadError from "@/components/LoadError";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import PodcastTile from "@/components/PodcastTile";
import Text from "@/components/Text";
import { filterPodcasts } from "@/podcasts";
import { useColors, useIsWide, useNavigation, usePagePadding } from "@/theme";

export default function Podcasts() {
  const colors = useColors();
  const isWide = useIsWide();
  const hasSidebarSearch = useNavigation() === "sidebar";
  const router = useRouter();
  const { data: podcasts, error, isRefetching, refetch } = useSubscriptions();
  const [width, setWidth] = useState(0);
  const [search, setSearch] = useState<string | null>(null);

  const gap = isWide ? 20 : 12;
  const padding = usePagePadding();
  const columns = Math.max(3, Math.floor((width - 2 * padding + gap) / (130 + gap)));
  const tileWidth = Math.floor((width - 2 * padding - gap * (columns - 1)) / columns);

  function measure(event: LayoutChangeEvent) {
    setWidth(event.nativeEvent.layout.width);
  }

  const actions = hasSidebarSearch ? (
    <Button icon="add" label="Add podcast" onPress={() => router.push("/add")} />
  ) : (
    <>
      <IconButton
        icon={search === null ? "search" : "close"}
        label={search === null ? "Search your podcasts" : "Close search"}
        onPress={() => setSearch(search === null ? "" : null)}
      />
      <IconButton icon="add" label="Add a podcast" onPress={() => router.push("/add")} />
    </>
  );

  return (
    <View onLayout={measure} style={{ flex: 1 }}>
      <PageHeader actions={actions} title="Podcasts" />
      <OfflineBar />
      {!hasSidebarSearch && search !== null && (
        <View style={{ paddingBottom: 16, paddingHorizontal: padding }}>
          <Field autoFocus label="Search your podcasts" onChangeText={setSearch} value={search} />
        </View>
      )}
      {!podcasts && !error && <ActivityIndicator color={colors.accent} style={{ marginTop: 40 }} />}
      {!podcasts && error && <View style={{ padding }}><LoadError error={error} onRetry={() => void refetch()} /></View>}
      {podcasts && width > 0 && (
        <FlatList
          columnWrapperStyle={{ gap }}
          contentContainerStyle={{ gap: 16, padding, paddingTop: 8 }}
          data={filterPodcasts(podcasts, hasSidebarSearch ? "" : search ?? "")}
          key={columns}
          keyExtractor={(podcast) => podcast.podcast_id}
          ListEmptyComponent={
            podcasts.length > 0 ? <Text color="dim">No matches</Text> : (
              <View style={{ alignItems: "flex-start", gap: 16 }}>
                <Text color="dim">Podcasts you add will show up here.</Text>
                <Button icon="add" label="Add your first podcast" onPress={() => router.push("/add")} />
              </View>
            )
          }
          numColumns={columns}
          onRefresh={() => void refetch()}
          refreshing={isRefetching}
          renderItem={({ item }) => <PodcastTile podcast={item} width={tileWidth} />}
        />
      )}
    </View>
  );
}
