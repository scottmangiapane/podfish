import { Link, useRouter } from "expo-router";
import { View } from "react-native";

import Cover from "@/components/Cover";
import IconButton from "@/components/IconButton";
import PlayerSubtitle from "@/components/player/PlayerSubtitle";
import { SwipeUp } from "@/components/player/Swipe";
import ProgressBar from "@/components/ProgressBar";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { formatDuration } from "@/format";
import { useNavigation } from "@/layout";
import { playback } from "@/player/playback";
import { SKIP_FORWARD_SECONDS } from "@/player/Player";
import { RADIUS, useColors } from "@/theme";

export default function MiniPlayer() {
  const colors = useColors();
  const navigation = useNavigation();
  const router = useRouter();
  const { duration, playing, position, track } = playback.use((state) => state);
  if (!track) return null;
  return (
    <SwipeUp onStart={() => router.navigate({ pathname: "/player", params: { swiping: "true" } })}>
      <View
        style={{
          backgroundColor: colors.player,
          borderRadius: RADIUS.medium,
          boxShadow: colors.edge,
          marginBottom: navigation === "tabs" ? 0 : 8, // Tabs already keep it away from the edge.
          marginHorizontal: 12,
          marginTop: 8,
        }}
      >
        <View style={{ alignItems: "center", flexDirection: "row", padding: 8 }}>
          <Link asChild href="/player">
            <Touchable
              accessibilityLabel={`Open player, ${track.title}`}
              style={{
                alignItems: "center",
                borderRadius: RADIUS.medium,
                flex: 1,
                flexDirection: "row",
                gap: 12,
                margin: -4, // Makes room for the highlight.
                padding: 4,
              }}
            >
              <Cover path={`/episodes/${track.id}/cover`} radius="small" size={48} title={track.podcastTitle} url={track.artworkUrl} />
              <View style={{ flex: 1 }}>
                <Text numberOfLines={1} weight="semibold">{track.title}</Text>
                <PlayerSubtitle color="dim" numberOfLines={1} size={14}>
                  {duration > position ? `${formatDuration(duration - position)} left` : track.podcastTitle}
                </PlayerSubtitle>
              </View>
            </Touchable>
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
        {/* Away from the edges, where it would look like a thick border. */}
        <View style={{ marginBottom: 4, marginHorizontal: 8 }}>
          <ProgressBar progress={duration > 0 ? position / duration : 0} />
        </View>
      </View>
    </SwipeUp>
  );
}
