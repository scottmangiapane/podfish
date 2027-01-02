import { View, type ViewStyle } from "react-native";

import { useColors, type TColors } from "@/theme";

export interface TTouchState {
  hovered?: boolean; // Only browsers have this.
  pressed: boolean;
}

interface TProps {
  color?: keyof TColors;
  onCover?: boolean; // Gray shows up on both black and white covers.
  radius?: ViewStyle["borderRadius"];
  state: TTouchState;
}

/** A see-through layer that fills what it's in. It's stronger for a press than for a mouse. */
export default function PressLayer({ color = "text", onCover = false, radius, state }: TProps) {
  const colors = useColors();
  if (!state.pressed && !state.hovered) return null;
  const [hoverOpacity, pressOpacity] = onCover ? [0.2, 0.35] : [0.08, 0.14];
  return (
    <View
      style={{
        backgroundColor: onCover ? "#808080" : colors[color],
        borderRadius: radius,
        bottom: 0,
        left: 0,
        opacity: state.pressed ? pressOpacity : hoverOpacity,
        pointerEvents: "none",
        position: "absolute",
        right: 0,
        top: 0,
      }}
    />
  );
}
