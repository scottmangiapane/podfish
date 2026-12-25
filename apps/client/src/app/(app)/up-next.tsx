import { useState } from "react";
import { ActivityIndicator, Pressable, RefreshControl, ScrollView, View } from "react-native";

import { useEpisodesInProgress } from "@/api/queries";
import LoadError from "@/components/LoadError";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import QueueList from "@/components/QueueList";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import TrackRow from "@/components/TrackRow";
import { formatDuration } from "@/format";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";
import { useColors, useIsWide } from "@/theme";

export default function UpNext() {
  const colors = useColors();
  const isWide = useIsWide();
  const tracks = queue.use((state) => state.tracks);
  const saved = progress.use((state) => state.episodes);
  const currentId = playback.use((state) => state.track?.id);
  const { data: inProgress, error, isRefetching, refetch } = useEpisodesInProgress();
  const [confirming, setConfirming] = useState(false);
  const [dragging, setDragging] = useState(false);

  const secondsLeft = tracks.reduce((sum, { duration, id }) => sum + Math.max(0, duration - (saved[id]?.position ?? 0)), 0);
  const queuedIds = new Set(tracks.map(({ id }) => id));
  // This device may know about newer progress than the server did.
  const unfinished = inProgress?.map(toTrack).filter(({ id }) =>
    id !== currentId && !queuedIds.has(id) && (!saved[id] || (saved[id].position > 0 && !saved[id].played)));

  function clear() {
    setConfirming(false);
    queue.clear();
  }

  const clearButton = tracks.length > 0 && (
    <Pressable
      accessibilityLabel="Clear queue"
      accessibilityRole="button"
      onPress={() => setConfirming(true)}
      style={{ justifyContent: "center", minHeight: 44, paddingHorizontal: 14 }}
    >
      <Text color="dim" weight="semibold">Clear</Text>
    </Pressable>
  );
  return (
    <View style={{ flex: 1 }}>
      <PageHeader actions={clearButton} title="Up next" />
      <OfflineBar />
      <ScrollView
        contentContainerStyle={{ padding: isWide ? 36 : 20, paddingTop: 4 }}
        refreshControl={<RefreshControl onRefresh={() => void Promise.all([refetch(), queue.sync()])} refreshing={isRefetching} />}
        scrollEnabled={!dragging}
      >
        <Text color="dim" role="heading" weight="bold">
          {secondsLeft > 0 ? `Queue, ${formatDuration(secondsLeft)}` : "Queue"}
        </Text>
        {tracks.length > 0 ? <QueueList onDragging={setDragging} tracks={tracks} /> : (
          <Text color="dim" style={{ paddingVertical: 12 }}>
            {'Nothing queued. Choose "Play next" or "Play last" in an episode\'s options to add it here.'}
          </Text>
        )}
        <Text color="dim" role="heading" style={{ marginTop: 18 }} weight="bold">Continue listening</Text>
        {!unfinished && !error && <ActivityIndicator color={colors.accent} style={{ marginTop: 20 }} />}
        {!unfinished && error && (
          <View style={{ paddingVertical: 12 }}><LoadError error={error} onRetry={() => void refetch()} /></View>
        )}
        {unfinished?.length === 0 && (
          <Text color="dim" style={{ paddingVertical: 12 }}>{"Episodes you haven't finished will show up here."}</Text>
        )}
        {unfinished?.map((track) => <TrackRow key={track.id} showProgress track={track} />)}
      </ScrollView>
      {confirming && (
        <Sheet onClose={() => setConfirming(false)} title="Clear your queue?">
          <SheetItem color="danger" icon="clear-all" label="Clear queue" onPress={clear} />
          <SheetItem icon="close" label="Cancel" onPress={() => setConfirming(false)} />
        </Sheet>
      )}
    </View>
  );
}
