import type { ReactNode } from "react";
import { useWindowDimensions, View } from "react-native";
import { GestureDetector, usePanGesture } from "react-native-gesture-handler";
import Animated, { useAnimatedStyle, useSharedValue, withSpring, withTiming } from "react-native-reanimated";
import { scheduleOnRN } from "react-native-worklets";

const FAST = 800; // Points per second. Quick swipes count even when they're short.
const MAX_SIDEWAYS: [number, number] = [-20, 20];
const START_DISTANCE = 12;

interface TProps {
  children: ReactNode;
  onSwipe: () => void;
}

/** Follows the finger down, then slides off the screen or springs back. */
export function SwipeDown({ children, onSwipe }: TProps) {
  const { height } = useWindowDimensions();
  const offset = useSharedValue(0);
  const style = useAnimatedStyle(() => ({ transform: [{ translateY: offset.get() }] }));
  const gesture = usePanGesture({
    activeOffsetY: START_DISTANCE,
    failOffsetX: MAX_SIDEWAYS,
    failOffsetY: -START_DISTANCE,
    onUpdate: ({ translationY }) => {
      offset.set(Math.max(0, translationY));
    },
    onDeactivate: ({ canceled, translationY, velocityY }) => {
      // Flicking back up means they changed their mind.
      const isFarEnough = velocityY > FAST || (translationY > height / 4 && velocityY > -FAST);
      if (canceled || !isFarEnough) {
        offset.set(withSpring(0, { overshootClamping: true }));
        return;
      }
      offset.set(withTiming(height, { duration: 200 }, (finished) => {
        if (finished) scheduleOnRN(onSwipe);
      }));
    },
  });
  return (
    <GestureDetector gesture={gesture}>
      <Animated.View style={[{ flex: 1 }, style]}>{children}</Animated.View>
    </GestureDetector>
  );
}

export function SwipeUp({ children, onSwipe }: TProps) {
  const gesture = usePanGesture({
    activeOffsetY: -START_DISTANCE,
    failOffsetX: MAX_SIDEWAYS,
    failOffsetY: START_DISTANCE,
    onActivate: () => {
      scheduleOnRN(onSwipe);
    },
  });
  return (
    <GestureDetector gesture={gesture}>
      <View collapsable={false}>{children}</View>
    </GestureDetector>
  );
}
