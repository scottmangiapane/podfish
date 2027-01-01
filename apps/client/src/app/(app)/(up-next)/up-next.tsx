import { useRouter } from "expo-router";
import { useRef, useState } from "react";
import { RefreshControl, ScrollView, View, type ScrollViewInstance } from "react-native";

import { useEpisodesInProgress } from "@/api/episodes";
import ConfirmSheet from "@/components/ConfirmSheet";
import QueueList from "@/components/episodes/QueueList";
import TrackRow from "@/components/episodes/TrackRow";
import IconButton from "@/components/IconButton";
import ListHeading from "@/components/ListHeading";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { formatDuration } from "@/format";
import { usePullToRefresh } from "@/hooks/usePullToRefresh";
import { useScrollToTop } from "@/hooks/useScrollToTop";
import { usePagePadding } from "@/layout";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress, realDuration } from "@/player/progress";
import { queue } from "@/player/queue";

export default function UpNext() {
  const router = useRouter();
  const padding = usePagePadding();
  const tracks = queue.use((state) => state.tracks);
  const saved = progress.use((state) => state.episodes);
  const currentId = playback.use((state) => state.track?.id);
  const query = useEpisodesInProgress();
  const pullToRefresh = usePullToRefresh(() => Promise.all([query.refetch(), queue.sync()]));
  const [confirming, setConfirming] = useState(false);
  const [dragging, setDragging] = useState(false);
  const scroll = useRef<ScrollViewInstance>(null);
  useScrollToTop(scroll);

  const secondsLeft = tracks.reduce((sum, { duration, id }) => sum + Math.max(0, realDuration(duration, saved[id]) - (saved[id]?.position ?? 0)), 0);
  const queuedIds = new Set(tracks.map(({ id }) => id));
  // This device may know about newer progress than the server did.
  const unfinished = query.data?.map(toTrack).filter(({ id }) =>
    id !== currentId && !queuedIds.has(id) && (!saved[id] || (saved[id].position > 0 && !saved[id].played)));

  function clear() {
    setConfirming(false);
    queue.clear();
  }

  const clearButton = tracks.length > 0 && (
    <Touchable
      accessibilityLabel="Clear queue"
      accessibilityRole="button"
      onPress={() => setConfirming(true)}
      style={{ borderRadius: 22, justifyContent: "center", minHeight: 44, paddingHorizontal: 12 }}
    >
      <Text color="dim" weight="semibold">Clear</Text>
    </Touchable>
  );
  return (
    <View style={{ flex: 1 }}>
      <PageHeader
        actions={<>{clearButton}<IconButton icon="history" label="Recently played" onPress={() => router.push("/history")} /></>}
        title="Up next"
      />
      <OfflineBar />
      <ScrollView
        contentContainerStyle={{ padding, paddingTop: 8 }}
        ref={scroll}
        refreshControl={<RefreshControl {...pullToRefresh} enabled={!dragging} />} // On Android, it would take over the drag.
        scrollEnabled={!dragging}
      >
        <ListHeading>{secondsLeft > 0 ? `Queue, ${formatDuration(secondsLeft)}` : "Queue"}</ListHeading>
        {tracks.length > 0 ? <QueueList onDragging={setDragging} tracks={tracks} /> : (
          <Text color="dim" style={{ paddingVertical: 12 }}>
            {'Nothing queued. Choose "Play next" or "Play last" in an episode\'s options to add it here.'}
          </Text>
        )}
        <ListHeading style={{ marginTop: 16 }}>Continue listening</ListHeading>
        {!unfinished && <View style={{ paddingVertical: 12 }}><LoadStatus hasOfflineBar query={query} /></View>}
        {unfinished?.length === 0 && (
          <Text color="dim" style={{ paddingVertical: 12 }}>{"Episodes you haven't finished will show up here."}</Text>
        )}
        {unfinished?.map((track) => <TrackRow key={track.id} showProgress track={track} />)}
      </ScrollView>
      {confirming && (
        <ConfirmSheet
          icon="clear-all"
          label="Clear queue"
          onCancel={() => setConfirming(false)}
          onConfirm={clear}
          title="Clear your queue?"
        />
      )}
    </View>
  );
}
