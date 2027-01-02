import { Link } from "expo-router";
import { View } from "react-native";

import Cover from "@/components/Cover";
import PlayControls from "@/components/player/PlayControls";
import PlayerMenu from "@/components/player/PlayerMenu";
import PlayerSubtitle from "@/components/player/PlayerSubtitle";
import Scrubber from "@/components/player/Scrubber";
import SpeedButton from "@/components/player/SpeedButton";
import VolumeControl from "@/components/player/VolumeControl";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { coverPaths } from "@/covers/coverSource";
import { playback } from "@/player/playback";
import { RADIUS, useColors } from "@/theme";

export default function PlayBar() {
  const colors = useColors();
  const track = playback.use((state) => state.track);
  if (!track) return null;
  return (
    <View
      style={{
        alignItems: "center",
        backgroundColor: colors.player,
        borderColor: colors.line,
        borderTopWidth: 1,
        flexDirection: "row",
        gap: 16,
        paddingHorizontal: 20,
        paddingVertical: 12,
      }}
    >
      {/* The sides are the same width, so that the controls stay in the middle. */}
      <View style={{ flex: 1 }}>
        <Link asChild href={{ pathname: "/episodes/[id]", params: { id: track.id } }}>
          <Touchable
            accessibilityLabel={`Show notes for ${track.title}`}
            style={{
              alignItems: "center",
              borderRadius: RADIUS.medium,
              flexDirection: "row",
              gap: 12,
              margin: -8, // Makes room for the highlight.
              padding: 8,
            }}
          >
            <Cover path={coverPaths.episode(track.id)} radius="small" size={56} title={track.podcastTitle} url={track.artworkUrl} />
            <View style={{ flex: 1 }}>
              <Text numberOfLines={1} weight="semibold">{track.title}</Text>
              <PlayerSubtitle color="dim" numberOfLines={1} size={14}>{track.podcastTitle}</PlayerSubtitle>
            </View>
          </Touchable>
        </Link>
      </View>
      <View style={{ gap: 4, width: "40%" }}>
        <PlayControls />
        <Scrubber inline />
      </View>
      <View style={{ alignItems: "center", flex: 1, flexDirection: "row", justifyContent: "flex-end", right: -12 }}>
        <VolumeControl />
        <SpeedButton plain />
        <PlayerMenu />
      </View>
    </View>
  );
}
