import Slider from "@react-native-community/slider";
import { useState } from "react";
import { View } from "react-native";

import Text from "@/components/Text";
import { formatTime } from "@/format";
import { playback } from "@/player/playback";
import { useColors } from "@/theme";

interface TProps {
  inline?: boolean; // Puts the times beside the slider instead of below it.
}

export default function Scrubber({ inline = false }: TProps) {
  const colors = useColors();
  const duration = playback.use((state) => state.duration);
  const position = playback.use((state) => Math.floor(state.position));
  const [dragPosition, setDragPosition] = useState<number | null>(null);
  const shown = Math.min(dragPosition ?? position, duration || Infinity);

  function seek(seconds: number) {
    setDragPosition(null);
    playback.seekTo(seconds);
  }

  const elapsed = <Text color="dim" size={13} style={{ fontVariant: ["tabular-nums"] }}>{formatTime(shown)}</Text>;
  const remaining = (
    <Text color="dim" size={13} style={{ fontVariant: ["tabular-nums"] }}>
      {duration > 0 ? `-${formatTime(duration - shown)}` : "-:--"}
    </Text>
  );
  const slider = (
    <Slider
      accessibilityLabel="Playback position"
      disabled={duration <= 0}
      maximumTrackTintColor={colors.line}
      maximumValue={duration || 1}
      minimumTrackTintColor={colors.accent}
      onSlidingComplete={seek}
      onValueChange={setDragPosition}
      step={1}
      style={{ height: 40, ...(inline && { flex: 1 }) }}
      thumbTintColor={colors.accent}
      value={position}
    />
  );

  if (inline) {
    return <View style={{ alignItems: "center", flex: 1, flexDirection: "row", gap: 12 }}>{elapsed}{slider}{remaining}</View>;
  }
  return (
    <View>
      {slider}
      <View style={{ flexDirection: "row", justifyContent: "space-between" }}>{elapsed}{remaining}</View>
    </View>
  );
}
