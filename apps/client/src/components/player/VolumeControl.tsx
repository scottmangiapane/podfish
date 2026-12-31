import Slider from "@react-native-community/slider";
import { useRef, useState } from "react";
import { Platform, View } from "react-native";

import IconButton from "@/components/IconButton";
import { playback } from "@/player/playback";
import { RADIUS, useColors } from "@/theme";

const BUTTON_SIZE = 44;
const SLIDER_WIDTH = 120;

interface TProps {
  opensDown?: boolean; // For when it's at the top of the screen.
}

/** Only shows up on computers. Phones and tablets have volume buttons. */
export default function VolumeControl({ opensDown = false }: TProps) {
  const colors = useColors();
  const muted = playback.use((state) => state.muted);
  const volume = playback.use((state) => state.volume);
  const volumeBeforeDrag = useRef(volume);
  const [isShown] = useState(() => isComputer() && canSetVolume());
  const [isHovered, setIsHovered] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  if (!isShown) return null;

  function startDrag() {
    volumeBeforeDrag.current = volume;
    setIsDragging(true);
  }

  function finishDrag(value: number) {
    setIsDragging(false);
    if (value > 0) return;
    // Unmuting after dragging it to zero should go back to a volume that can be heard.
    playback.setVolume(volumeBeforeDrag.current);
    playback.setMuted(true);
  }

  const shown = muted ? 0 : volume;
  return (
    <View onPointerEnter={() => setIsHovered(true)} onPointerLeave={() => setIsHovered(false)}>
      <IconButton
        icon={shown === 0 ? "volume-off" : shown < 0.5 ? "volume-down" : "volume-up"}
        label={muted ? "Unmute" : "Mute"}
        onPress={() => playback.setMuted(!muted)}
        size={BUTTON_SIZE}
      />
      {(isHovered || isDragging) && (
        <View
          style={{
            backgroundColor: colors.background,
            borderColor: colors.line,
            borderRadius: RADIUS.medium,
            borderWidth: 1,
            left: (BUTTON_SIZE - SLIDER_WIDTH) / 2 - 12,
            paddingHorizontal: 12,
            paddingVertical: 8,
            position: "absolute",
            [opensDown ? "top" : "bottom"]: BUTTON_SIZE,
            zIndex: 1,
          }}
        >
          <Slider
            accessibilityLabel="Volume"
            maximumTrackTintColor={colors.line}
            maximumValue={1}
            minimumTrackTintColor={colors.accent}
            onSlidingComplete={finishDrag}
            onSlidingStart={startDrag}
            onValueChange={playback.setVolume}
            step={0.05}
            style={{ height: 28, width: SLIDER_WIDTH }}
            thumbTintColor={colors.accent}
            value={shown}
          />
        </View>
      )}
    </View>
  );
}

// Goes by the mouse or trackpad, since a small window can be on a computer too.
function isComputer() {
  return Platform.OS === "web" && window.matchMedia("(hover: hover) and (pointer: fine)").matches;
}

// iPads can have a trackpad, but Apple only lets their volume buttons change it.
function canSetVolume() {
  const audio = new Audio();
  audio.volume = 0.5;
  return audio.volume === 0.5;
}
