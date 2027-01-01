import type { ReactNode } from "react";
import { Pressable, StyleSheet, type PressableProps, type StyleProp, type ViewStyle } from "react-native";

import PressLayer from "@/components/PressLayer";
import type { TColors } from "@/theme";

export interface TTouchState {
  hovered?: boolean; // Only browsers have this.
  pressed: boolean;
}

const SCROLL_DELAY = 100;

interface TProps extends Omit<PressableProps, "children" | "style"> {
  children?: ReactNode | ((state: TTouchState) => ReactNode);
  feedback?: "fade" | "layer" | "none"; // "none" is for children that show it themselves.
  layerColor?: keyof TColors;
  scrolls?: boolean; // For things that scroll or swipe. Waits a moment, so that starting to doesn't look like a press.
  style?: StyleProp<ViewStyle>;
}

/** Shows when it's pressed or a mouse is over it, without fading what's inside. Only disabled ones look faded. */
export default function Touchable({ children, disabled, feedback = "layer", layerColor, scrolls = false, style, ...props }: TProps) {
  const radius = StyleSheet.flatten(style)?.borderRadius;
  return (
    <Pressable
      {...props}
      disabled={disabled}
      style={({ pressed }) => [style, { opacity: disabled ? 0.6 : feedback === "fade" && pressed ? 0.7 : 1 }]}
      unstable_pressDelay={scrolls ? SCROLL_DELAY : undefined}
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
