import { Link, useRouter } from "expo-router";
import { useEffect } from "react";
import { StyleSheet, View } from "react-native";

import Cover from "@/components/Cover";
import IconButton from "@/components/IconButton";
import PlayerSubtitle from "@/components/player/PlayerSubtitle";
import { SwipeUp } from "@/components/player/Swipe";
import ProgressBar from "@/components/ProgressBar";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { coverPaths, saveCovers } from "@/covers/coverSource";
import { formatDuration } from "@/format";
import { useNavigation } from "@/layout";
import { playback } from "@/player/playback";
import { SKIP_FORWARD_SECONDS } from "@/player/Player";
import { RADIUS, useColors } from "@/theme";

// Browsers ignore "box-none" unless it's in a style sheet, and then the row blocks the link behind it.
const styles = StyleSheet.create({ touchesGoThrough: { pointerEvents: "box-none" } });

export default function MiniPlayer() {
  const router = useRouter();
  const track = playback.use((state) => state.track);

  useEffect(() => {
    if (track) void saveCovers(track); // So that the player has them as soon as it opens.
  }, [track]);

  if (!track) return null;
  return (
    <SwipeUp onStart={() => router.navigate("/player")}>
      <MiniPlayerCard />
    </SwipeUp>
  );
}

/** The player also has one of these, which it fades into when it's closed. */
export function MiniPlayerCard({ isCopy = false }: { isCopy?: boolean }) {
  const colors = useColors();
  const navigation = useNavigation();
  const { duration, playing, position, track } = playback.use((state) => state);
  if (!track) return null;
  return (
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
      {/* Behind everything, so that all of it lights up. Touches go through to it, except on the buttons. */}
      <Link asChild href="/player">
        <Touchable
          accessibilityLabel={`Open player, ${track.title}`}
          style={{ borderRadius: RADIUS.medium, inset: 0, position: "absolute" }}
        />
      </Link>
      <View style={[{ alignItems: "center", flexDirection: "row", padding: 8 }, styles.touchesGoThrough]}>
        <View style={{ alignItems: "center", flex: 1, flexDirection: "row", gap: 12, pointerEvents: "none" }}>
          {/* Screen readers get these from the link. */}
          <View aria-hidden>
            <Cover
              fades={!isCopy} // The real one is already showing it.
              path={coverPaths.episode(track.id)}
              radius="small"
              size={48}
              title={track.podcastTitle}
              url={track.artworkUrl}
            />
          </View>
          <View style={{ flex: 1 }}>
            <Text aria-hidden numberOfLines={1} weight="semibold">{track.title}</Text>
            <PlayerSubtitle color="dim" numberOfLines={1} size={14}>
              {duration > position ? `${formatDuration(duration - position)} left` : track.podcastTitle}
            </PlayerSubtitle>
          </View>
        </View>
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
      <View style={{ marginBottom: 4, marginHorizontal: 8, pointerEvents: "none" }}>
        <ProgressBar progress={duration > 0 ? position / duration : 0} />
      </View>
    </View>
  );
}
