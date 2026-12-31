import { useLocalSearchParams, useRouter } from "expo-router";
import { useEffect } from "react";
import { useWindowDimensions, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Cover from "@/components/Cover";
import IconButton from "@/components/IconButton";
import CoverTint from "@/components/player/CoverTint";
import PlayControls from "@/components/player/PlayControls";
import PlayerMenu from "@/components/player/PlayerMenu";
import PlayerSubtitle from "@/components/player/PlayerSubtitle";
import Scrubber from "@/components/player/Scrubber";
import SpeedButton from "@/components/player/SpeedButton";
import { SwipeDown } from "@/components/player/Swipe";
import VolumeControl from "@/components/player/VolumeControl";
import Text from "@/components/Text";
import { useLeavePlayer } from "@/hooks/useLeavePlayer";
import { usePageTitle } from "@/hooks/usePageTitle";
import { useHasPlayBar } from "@/layout";
import { playback } from "@/player/playback";
import { useColors } from "@/theme";

const MAX_COVER = 420;
const MIN_COVER = 120;
const CONTROLS_HEIGHT = 432; // Everything except the cover.
const HEADER_HEIGHT = 72; // What's above and below the cover when it's beside the controls.

export default function Player() {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const isHidden = useHasPlayBar(); // It has the same controls.
  const { height, width } = useWindowDimensions();
  const leavePlayer = useLeavePlayer();
  const router = useRouter();
  const { swiping } = useLocalSearchParams<{ swiping?: string }>(); // Whether the mini player is being swiped up.
  const track = playback.use((state) => state.track);
  usePageTitle(track?.title ?? "Now playing");
  const isSideways = width > height && width >= 560 && height < 600;
  const freeHeight = height - insets.top - insets.bottom - (isSideways ? HEADER_HEIGHT : CONTROLS_HEIGHT);
  const coverSize = Math.min(MAX_COVER, freeHeight, isSideways ? width * 0.4 : width - 48);

  useEffect(() => {
    if (!track) leavePlayer(); // Such as when the last episode finishes.
    else if (isHidden) leavePlayer({ pathname: "/episodes/[id]", params: { id: track.id } });
  }, [isHidden, leavePlayer, track]);

  if (!track || isHidden) return null;

  const cover = coverSize >= MIN_COVER && (
    <Cover large path={`/episodes/${track.id}/cover`} radius="large" size={coverSize} title={track.podcastTitle} url={track.artworkUrl} />
  );
  const controls = (
    <>
      <Text numberOfLines={isSideways ? 2 : 3} role="heading" size={isSideways ? 20 : 24} weight="bold">{track.title}</Text>
      <PlayerSubtitle color="accent" numberOfLines={1} style={{ marginBottom: isSideways ? 4 : 16, marginTop: 4 }} weight="semibold">
        {track.podcastTitle}
      </PlayerSubtitle>
      <Scrubber />
      <View style={{ marginVertical: isSideways ? 4 : 16 }}><PlayControls large /></View>
    </>
  );
  return (
    <SwipeDown isOpening={swiping !== undefined} onOpen={() => router.setParams({ swiping: undefined })} onSwipe={() => leavePlayer()}>
      <View style={{ backgroundColor: colors.background, flex: 1 }}>
        <CoverTint track={track}>
          <View
            style={{
              alignSelf: "center",
              flex: 1,
              maxWidth: isSideways ? undefined : 520,
              paddingBottom: insets.bottom + (isSideways ? 12 : 20),
              paddingLeft: insets.left + 24,
              paddingRight: insets.right + 24,
              paddingTop: insets.top + 8,
              width: "100%",
            }}
          >
            <View style={{ alignItems: "center", flexDirection: "row", justifyContent: "space-between", marginHorizontal: -12 }}>
              <IconButton
                icon="keyboard-arrow-down"
                iconSize={32}
                label="Close player"
                onPress={() => leavePlayer()}
              />
              {!isSideways && <Text color="dim" size={14} weight="semibold">Now playing</Text>}
              <View style={{ alignItems: "center", flexDirection: "row", gap: 4 }}>
                {isSideways && <><VolumeControl opensDown /><SpeedButton /></>}
                <PlayerMenu />
              </View>
            </View>
            {isSideways ? (
              <View style={{ alignItems: "center", flex: 1, flexDirection: "row", gap: 32 }}>
                {cover}
                <View style={{ flex: 1 }}>{controls}</View>
              </View>
            ) : (
              <>
                <View style={{ alignItems: "center", flex: 1, justifyContent: "center" }}>{cover}</View>
                {controls}
                <View style={{ alignItems: "center", flexDirection: "row", gap: 12, justifyContent: "center" }}>
                  <VolumeControl />
                  <SpeedButton />
                </View>
              </>
            )}
          </View>
        </CoverTint>
      </View>
    </SwipeDown>
  );
}
