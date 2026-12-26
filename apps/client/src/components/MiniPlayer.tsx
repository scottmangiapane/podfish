import { Link, useRouter } from "expo-router";
import { Pressable, View } from "react-native";

import Cover from "@/components/Cover";
import IconButton from "@/components/IconButton";
import { SwipeUp } from "@/components/Swipe";
import Text from "@/components/Text";
import { formatDuration } from "@/format";
import { SKIP_FORWARD_SECONDS } from "@/player/Player";
import { playback } from "@/player/playback";
import { useColors } from "@/theme";

export default function MiniPlayer() {
  const colors = useColors();
  const router = useRouter();
  const { duration, playing, position, track } = playback.use((state) => state);
  if (!track) return null;
  const progress = duration > 0 ? Math.min(position / duration, 1) : 0;
  return (
    <SwipeUp onSwipe={() => router.navigate("/player")}>
      <View style={{ backgroundColor: colors.card, borderRadius: 14, marginHorizontal: 10, marginTop: 8, overflow: "hidden" }}>
        <View style={{ alignItems: "center", flexDirection: "row", padding: 8 }}>
          <Link asChild href="/player">
            <Pressable accessibilityLabel={`Open player, ${track.title}`} style={{ alignItems: "center", flex: 1, flexDirection: "row", gap: 12 }}>
              <Cover path={`/episodes/${track.id}/cover`} radius={8} size={46} title={track.podcastTitle} url={track.artworkUrl} />
              <View style={{ flex: 1 }}>
                <Text numberOfLines={1} weight="semibold">{track.title}</Text>
                <Text color="dim" numberOfLines={1} size={13}>
                  {duration > position ? `${formatDuration(duration - position)} left` : track.podcastTitle}
                </Text>
              </View>
            </Pressable>
          </Link>
          <IconButton
            icon="forward-30"
            iconSize={28}
            label={`Skip forward ${SKIP_FORWARD_SECONDS} seconds`}
            onPress={() => playback.skip(SKIP_FORWARD_SECONDS)}
          />
          <IconButton
            color="accent"
            icon={playing ? "pause" : "play-arrow"}
            iconSize={32}
            label={playing ? "Pause" : "Play"}
            onPress={playback.toggle}
          />
        </View>
        <View style={{ backgroundColor: colors.line, height: 3 }}>
          <View style={{ backgroundColor: colors.accent, height: 3, width: `${progress * 100}%` }} />
        </View>
      </View>
    </SwipeUp>
  );
}
