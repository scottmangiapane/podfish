import { useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, FlatList, View, type LayoutChangeEvent } from "react-native";

import { useSubscriptions } from "@/api/queries";
import Button from "@/components/Button";
import Field from "@/components/Field";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import { PageHeader } from "@/components/Page";
import PodcastTile from "@/components/PodcastTile";
import Text from "@/components/Text";
import { downloads } from "@/player/downloads";
import { filterPodcasts } from "@/podcasts";
import { useColors, useIsWide } from "@/theme";

export default function Podcasts() {
  const colors = useColors();
  const isWide = useIsWide();
  const router = useRouter();
  const { data: podcasts, error, isRefetching, refetch } = useSubscriptions();
  const hasDownloads = downloads.use(({ items }) => items.length > 0);
  const [width, setWidth] = useState(0);
  const [search, setSearch] = useState<string | null>(null);

  const gap = isWide ? 20 : 12;
  const padding = isWide ? 36 : 20;
  const columns = Math.max(3, Math.floor((width - 2 * padding + gap) / ((isWide ? 160 : 130) + gap)));
  const tileWidth = Math.floor((width - 2 * padding - gap * (columns - 1)) / columns);

  function measure(event: LayoutChangeEvent) {
    setWidth(event.nativeEvent.layout.width);
  }

  const actions = isWide ? (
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
      {!isWide && search !== null && (
        <View style={{ paddingBottom: 14, paddingHorizontal: padding }}>
          <Field autoFocus label="Search your podcasts" onChangeText={setSearch} value={search} />
        </View>
      )}
      {!podcasts && !error && <ActivityIndicator color={colors.accent} style={{ marginTop: 40 }} />}
      {!podcasts && error && (
        <View style={{ alignItems: "flex-start", gap: 16, padding }}>
          <Message error={error} />
          {hasDownloads && (
            <Button icon="download-done" label="Go to your downloads" onPress={() => router.push("/you/downloads")} />
          )}
          <Button label="Try again" onPress={() => void refetch()} variant="secondary" />
        </View>
      )}
      {podcasts && width > 0 && (
        <FlatList
          columnWrapperStyle={{ gap }}
          contentContainerStyle={{ gap: 16, padding, paddingTop: 4 }}
          data={filterPodcasts(podcasts, isWide ? "" : search ?? "")}
          key={columns}
          keyExtractor={(podcast) => podcast.podcast_id}
          ListEmptyComponent={
            podcasts.length > 0 ? <Text color="dim">No matches</Text> : (
              <View style={{ alignItems: "flex-start", gap: 16 }}>
                <Text color="dim" size={16}>Podcasts you add will show up here.</Text>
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
