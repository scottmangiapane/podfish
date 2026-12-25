import { useRouter } from "expo-router";
import { useEffect } from "react";
import { Platform, useWindowDimensions, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Cover from "@/components/Cover";
import IconButton from "@/components/IconButton";
import PlayControls from "@/components/PlayControls";
import PlayerMenu from "@/components/PlayerMenu";
import Scrubber from "@/components/Scrubber";
import SpeedButton from "@/components/SpeedButton";
import Text from "@/components/Text";
import { usePageTitle } from "@/pageTitle";
import { playback } from "@/player/playback";
import { useIsWide } from "@/theme";

const MAX_COVER = 420;
const CONTROLS_HEIGHT = 420; // Everything except the cover.

export default function Player() {
  const insets = useSafeAreaInsets();
  // Wide windows have the same controls in the play bar. Phones keep the player open when they're turned sideways.
  const isHidden = useIsWide() && Platform.OS === "web";
  const { height, width } = useWindowDimensions();
  const router = useRouter();
  const track = playback.use((state) => state.track);
  usePageTitle(track?.title ?? "Now playing");
  const coverSize = Math.max(120, Math.min(MAX_COVER, width - 64, height - insets.top - insets.bottom - CONTROLS_HEIGHT));

  useEffect(() => {
    if (!track) router.replace("/");
    // Unlike replace, this reuses the page that the player was opened from.
    else if (isHidden) router.dismissTo({ pathname: "/episodes/[id]", params: { id: track.id } });
  }, [isHidden, router, track]);

  if (!track || isHidden) return null;
  return (
    <View
      style={{
        alignSelf: "center",
        flex: 1,
        maxWidth: 520,
        paddingBottom: insets.bottom + 20,
        paddingHorizontal: 28,
        paddingTop: insets.top + 8,
        width: "100%",
      }}
    >
      <View style={{ alignItems: "center", flexDirection: "row", justifyContent: "space-between", marginHorizontal: -12 }}>
        <IconButton
          icon="keyboard-arrow-down"
          iconSize={30}
          label="Close player"
          onPress={() => router.canGoBack() ? router.back() : router.replace("/")}
        />
        <Text color="dim" size={14} weight="semibold">Now playing</Text>
        <PlayerMenu />
      </View>
      <View style={{ alignItems: "center", flex: 1, justifyContent: "center" }}>
        <Cover large path={`/episodes/${track.id}/cover`} radius={18} size={coverSize} title={track.podcastTitle} url={track.artworkUrl} />
      </View>
      <Text numberOfLines={3} role="heading" size={24} weight="bold">{track.title}</Text>
      <Text color="accent" numberOfLines={1} size={16} style={{ marginBottom: 14, marginTop: 4 }} weight="semibold">
        {track.podcastTitle}
      </Text>
      <Scrubber />
      <View style={{ marginVertical: 14 }}><PlayControls large /></View>
      <View style={{ alignItems: "center" }}><SpeedButton /></View>
    </View>
  );
}
