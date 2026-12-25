import { Link } from "expo-router";
import { Pressable, View } from "react-native";

import Cover from "@/components/Cover";
import PlayControls from "@/components/PlayControls";
import PlayerMenu from "@/components/PlayerMenu";
import Scrubber from "@/components/Scrubber";
import SpeedButton from "@/components/SpeedButton";
import Text from "@/components/Text";
import { playback } from "@/player/playback";
import { useColors } from "@/theme";

export default function PlayBar() {
  const colors = useColors();
  const track = playback.use((state) => state.track);
  if (!track) return null;
  return (
    <View
      style={{
        alignItems: "center",
        backgroundColor: colors.card,
        borderColor: colors.line,
        borderTopWidth: 1,
        flexDirection: "row",
        gap: 24,
        paddingHorizontal: 24,
        paddingVertical: 12,
      }}
    >
      <Link asChild href={{ pathname: "/episodes/[id]", params: { id: track.id } }}>
        <Pressable accessibilityLabel={`Show notes for ${track.title}`} style={{ alignItems: "center", flex: 1, flexDirection: "row", gap: 14 }}>
          <Cover path={`/episodes/${track.id}/cover`} radius={8} size={56} title={track.podcastTitle} url={track.artworkUrl} />
          <View style={{ flex: 1 }}>
            <Text numberOfLines={1} weight="semibold">{track.title}</Text>
            <Text color="dim" numberOfLines={1} size={14}>{track.podcastTitle}</Text>
          </View>
        </Pressable>
      </Link>
      <View style={{ alignItems: "center", flex: 2, flexDirection: "row", gap: 14 }}>
        <PlayControls />
        <Scrubber inline />
      </View>
      <View style={{ alignItems: "center", flexDirection: "row", gap: 4 }}>
        <SpeedButton />
        <PlayerMenu />
      </View>
    </View>
  );
}
