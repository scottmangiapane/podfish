import { useState, type ReactNode } from "react";
import { View } from "react-native";
import Animated, { FadeIn } from "react-native-reanimated";

import { useCoverColor } from "@/covers/coverColors";
import { mix, tint } from "@/covers/tint";
import type { TTrack } from "@/player/Player";
import { TintedContext, useColors } from "@/theme";

interface TProps {
  children: ReactNode;
  track: TTrack;
}

/** Fills the player with some of the cover's color. */
export default function CoverTint({ children, track }: TProps) {
  const color = useCoverColor(track);
  const [firstColor] = useState(color); // It's already there when the player opens, so only later ones fade in.
  return (
    <TintedContext value={color !== ""}>
      <View style={{ flex: 1 }}>
        {color !== "" && <Background color={color} fades={color !== firstColor} key={color} />}
        {children}
      </View>
    </TintedContext>
  );
}

function Background({ color, fades }: { color: string; fades: boolean }) {
  const colors = useColors();
  const top = tint(color, colors);
  return (
    <Animated.View
      entering={fades ? FadeIn.duration(150) : undefined}
      style={{
        backgroundImage: `linear-gradient(${top}, ${mix(colors.background, top, 0.45)})`,
        inset: 0,
        pointerEvents: "none",
        position: "absolute",
      }}
    />
  );
}
