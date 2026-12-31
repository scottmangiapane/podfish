import { ActivityIndicator, View } from "react-native";

import IconButton from "@/components/IconButton";
import { playback } from "@/player/playback";
import { SKIP_BACK_SECONDS, SKIP_FORWARD_SECONDS } from "@/player/Player";
import { useColors } from "@/theme";

interface TProps {
  large?: boolean;
}

export default function PlayControls({ large = false }: TProps) {
  const colors = useColors();
  const loading = playback.use((state) => state.loading);
  const playing = playback.use((state) => state.playing);
  const size = large ? 80 : 44;
  const skipSize = large ? 56 : 44;
  return (
    <View style={{ alignItems: "center", flexDirection: "row", gap: large ? 28 : 8, justifyContent: "center" }}>
      <IconButton
        icon="replay-10"
        iconSize={large ? 40 : 28}
        label={`Skip back ${SKIP_BACK_SECONDS} seconds`}
        onPress={() => playback.skip(-SKIP_BACK_SECONDS)}
        size={skipSize}
      />
      <View>
        <IconButton
          background="accent"
          color="onAccent"
          icon={playing ? "pause" : "play-arrow"}
          iconSize={large ? 48 : 28}
          label={playing ? "Pause" : "Play"}
          onPress={playback.toggle}
          size={size}
        />
        {loading && (
          <ActivityIndicator
            color={colors.accent}
            size={size + 12}
            style={{ left: -6, pointerEvents: "none", position: "absolute", top: -6 }}
          />
        )}
      </View>
      <IconButton
        icon="forward-30"
        iconSize={large ? 40 : 28}
        label={`Skip forward ${SKIP_FORWARD_SECONDS} seconds`}
        onPress={() => playback.skip(SKIP_FORWARD_SECONDS)}
        size={skipSize}
      />
    </View>
  );
}
