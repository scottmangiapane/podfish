import { useEffect, type ReactNode } from "react";
import { useWindowDimensions, View } from "react-native";
import { GestureDetector, usePanGesture } from "react-native-gesture-handler";
import Animated, {
  interpolate, makeMutable, useAnimatedReaction, useAnimatedStyle, useSharedValue, withSpring, withTiming,
} from "react-native-reanimated";
import { scheduleOnRN, scheduleOnUI } from "react-native-worklets";

const FADE_DISTANCE = 160; // Long enough to see the mini player move.
const FAST = 800; // Points per second. Quick swipes count even when they're short.
const MAX_SIDEWAYS: [number, number] = [-20, 20];
const START_DISTANCE = 12;

// Shared, because swiping up on the mini player moves a different page.
const opening = {
  isReady: makeMutable(false), // Whether the page is there yet.
  offset: makeMutable(0),
  start: makeMutable(0), // Where the mini player is.
  state: makeMutable<"swiping" | "opening" | "opened" | "canceled">("swiping"),
};

function finishOpening() {
  "worklet";
  opening.offset.set(withTiming(0, { duration: 200 }, (finished) => {
    if (finished) opening.state.set("opened");
  }));
}

interface TSwipeDownProps {
  children: ReactNode;
  isOpening: boolean; // Whether SwipeUp is in charge of it.
  onOpen: () => void;
  onSwipe: () => void;
}

/** Follows the finger down, then slides off the screen or springs back. */
export function SwipeDown({ children, isOpening, onOpen, onSwipe }: TSwipeDownProps) {
  const { height } = useWindowDimensions();
  const offset = useSharedValue(0);
  const style = useAnimatedStyle(() => {
    if (!isOpening) return { opacity: 1, transform: [{ translateY: offset.get() }] };
    const start = opening.start.get();
    return {
      opacity: interpolate(opening.offset.get(), [start - FADE_DISTANCE, start], [1, 0], "clamp"),
      transform: [{ translateY: opening.offset.get() }],
    };
  });
  useEffect(() => () => opening.isReady.set(false), []);
  // This also runs at the start, since a quick swipe can end before the page is ready.
  useAnimatedReaction(() => isOpening ? opening.state.get() : null, (state, previous) => {
    if (state === previous) return;
    if (state === "opened") scheduleOnRN(onOpen);
    if (state === "canceled") scheduleOnRN(onSwipe);
  });
  const gesture = usePanGesture({
    activeOffsetY: START_DISTANCE,
    enabled: !isOpening,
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
      <Animated.View onLayout={() => scheduleOnUI(setReady)} style={[{ flex: 1 }, style]}>{children}</Animated.View>
    </GestureDetector>
  );
}

/** Quick swipes can end before the page is ready. Without waiting for it, it would suddenly appear at the end. */
function setReady() {
  "worklet";
  if (opening.isReady.get()) return;
  opening.isReady.set(true);
  if (opening.state.get() === "opening") finishOpening();
}

interface TSwipeUpProps {
  children: ReactNode;
  onStart: () => void; // Should open a page that uses SwipeDown.
}

/** Pulls up a page that follows the finger, then opens the rest of the way or goes back down. What's inside moves along
 * with the top of the page, which fades in over it, so that one seems to turn into the other. */
export function SwipeUp({ children, onStart }: TSwipeUpProps) {
  const { height } = useWindowDimensions();
  const style = useAnimatedStyle(() => {
    const isMoving = opening.state.get() === "swiping" || opening.state.get() === "opening";
    // Once the page is open, this goes back to where it was.
    return { transform: [{ translateY: isMoving ? opening.offset.get() - opening.start.get() : 0 }] };
  });
  // Otherwise, it could come back halfway up, such as if the last episode ends during a swipe.
  useEffect(() => () => opening.state.set("opened"), []);
  const gesture = usePanGesture({
    activeOffsetY: -START_DISTANCE,
    failOffsetX: MAX_SIDEWAYS,
    failOffsetY: START_DISTANCE,
    onActivate: ({ absoluteY, translationY, y }) => {
      const start = absoluteY - y;
      opening.start.set(start);
      opening.offset.set(start + translationY);
      opening.state.set("swiping");
      scheduleOnRN(onStart);
    },
    onUpdate: ({ translationY }) => {
      opening.offset.set(Math.max(0, opening.start.get() + Math.min(0, translationY)));
    },
    onDeactivate: ({ canceled, translationY, velocityY }) => {
      // Flicking back down means they changed their mind.
      const isFarEnough = velocityY < -FAST || (translationY < -height / 4 && velocityY < FAST);
      if (!canceled && isFarEnough) {
        opening.state.set("opening");
        if (opening.isReady.get()) finishOpening();
        return;
      }
      opening.offset.set(withTiming(opening.start.get(), { duration: 200 }, (finished) => {
        if (finished) opening.state.set("canceled");
      }));
    },
  });
  return (
    <GestureDetector gesture={gesture}>
      {/* This part stays still, since the gesture needs to know where the mini player normally is. */}
      <View collapsable={false}>
        <Animated.View style={style}>{children}</Animated.View>
      </View>
    </GestureDetector>
  );
}
