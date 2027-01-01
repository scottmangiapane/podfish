import { useRef, useState } from "react";
import { Animated, Platform, View, type GestureResponderEvent, type ViewStyle } from "react-native";

import { COVER_ROW_HEIGHT } from "@/components/CoverRow";
import TrackRow from "@/components/episodes/TrackRow";
import Icon from "@/components/Icon";
import type { TTrack } from "@/player/Player";
import { queue } from "@/player/queue";
import { useColors } from "@/theme";

// Without this, touch screens scroll the page instead of dragging.
const HANDLE_STYLE = Platform.select({ web: { cursor: "grab", touchAction: "none", userSelect: "none" } }) as ViewStyle;

interface TDrag {
  id: string;
  startY: number;
  to: number;
}

interface TProps {
  onDragging: (dragging: boolean) => void;
  tracks: TTrack[];
}

export default function QueueList({ onDragging, tracks }: TProps) {
  const colors = useColors();
  const [drag, setDrag] = useState<TDrag | null>(null);
  const [offset] = useState(() => new Animated.Value(0));
  // A quick drag can end before the state above has updated, so events use this instead.
  const latest = useRef<TDrag | null>(null);
  const from = drag ? indexOf(drag.id) : -1;

  // Looked up each time, since the queue can change in the middle of a drag.
  function indexOf(trackId: string) {
    return tracks.findIndex(({ id }) => id === trackId);
  }

  function update(next: TDrag | null) {
    latest.current = next;
    setDrag(next);
  }

  function start(id: string, index: number, event: GestureResponderEvent) {
    offset.setValue(0);
    update({ id, startY: event.nativeEvent.pageY, to: index });
    onDragging(true);
  }

  function move(event: GestureResponderEvent) {
    const current = latest.current;
    if (!current) return;
    const distance = event.nativeEvent.pageY - current.startY;
    offset.setValue(distance);
    const to = Math.max(0, Math.min(tracks.length - 1, indexOf(current.id) + Math.round(distance / COVER_ROW_HEIGHT)));
    if (to !== current.to) update({ ...current, to });
  }

  function end(drop: boolean) {
    const current = latest.current;
    const track = tracks.find(({ id }) => id === current?.id);
    if (drop && current && track && current.to !== indexOf(track.id)) {
      const others = tracks.filter(({ id }) => id !== track.id);
      queue.insert(track, others[current.to - 1]?.id);
    } else {
      offset.setValue(0); // React doesn't know that it moved, so it wouldn't put it back.
    }
    update(null);
    onDragging(false);
  }

  function shift(index: number) {
    if (!drag || from < 0) return 0;
    if (index > from && index <= drag.to) return -COVER_ROW_HEIGHT;
    if (index < from && index >= drag.to) return COVER_ROW_HEIGHT;
    return 0;
  }

  return (
    <View>
      {tracks.map((track, index) => {
        const dragging = index === from;
        return (
          <Animated.View
            key={track.id}
            style={{
              backgroundColor: dragging ? colors.background : undefined,
              transform: [{ translateY: dragging ? offset : shift(index) }],
              zIndex: dragging ? 1 : 0,
            }}
          >
            <TrackRow track={track}>
              {/* Hidden from screen readers, which can use "Play next" and "Play last" instead. */}
              <View
                aria-hidden
                onMoveShouldSetResponder={() => true}
                onResponderGrant={(event) => start(track.id, index, event)}
                onResponderMove={move}
                onResponderRelease={() => end(true)}
                onResponderTerminate={() => end(false)}
                onResponderTerminationRequest={() => false}
                onStartShouldSetResponder={() => true}
                style={[{ alignItems: "center", height: COVER_ROW_HEIGHT, justifyContent: "center", width: 44 }, HANDLE_STYLE]}
                testID="drag-handle"
              >
                <Icon color="dim" name="drag-handle" />
              </View>
            </TrackRow>
          </Animated.View>
        );
      })}
    </View>
  );
}
