import type { ReactNode } from "react";
import { Pressable, StyleSheet, type PressableProps, type StyleProp, type ViewStyle } from "react-native";

import PressLayer from "@/components/PressLayer";
import type { TColors } from "@/theme";

export interface TTouchState {
  hovered?: boolean; // Only browsers have this.
  pressed: boolean;
}

const PRESS_DELAY = 100; // Starting to scroll or swipe shouldn't look like a press. Quick taps still show up at the end.

interface TProps extends Omit<PressableProps, "children" | "style"> {
  children?: ReactNode | ((state: TTouchState) => ReactNode);
  feedback?: "fade" | "layer" | "none"; // "none" is for children that show it themselves.
  layerColor?: keyof TColors;
  style?: StyleProp<ViewStyle>;
}

/** Shows when it's pressed or a mouse is over it, without fading what's inside. Only disabled ones look faded. */
export default function Touchable({ children, disabled, feedback = "layer", layerColor, style, ...props }: TProps) {
  const radius = StyleSheet.flatten(style)?.borderRadius;
  return (
    <Pressable
      {...props}
      disabled={disabled}
      style={({ pressed }) => [style, { opacity: disabled ? 0.6 : feedback === "fade" && pressed ? 0.7 : 1 }]}
      unstable_pressDelay={PRESS_DELAY}
    >
      {(state: TTouchState) => (
        <>
          {feedback === "layer" && !disabled && <PressLayer color={layerColor} radius={radius} state={state} />}
          {typeof children === "function" ? children(state) : children}
        </>
      )}
    </Pressable>
  );
}
