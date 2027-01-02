import { Stack } from "expo-router";
import { useEffect, useState, type ReactNode } from "react";
import { BackHandler, useWindowDimensions, View } from "react-native";
import { GestureDetector, usePanGesture } from "react-native-gesture-handler";
import Animated, {
  Easing, interpolate, makeMutable, measure, useAnimatedReaction, useAnimatedRef, useAnimatedStyle, useDerivedValue,
  useSharedValue, withTiming, type AnimatedRef,
} from "react-native-reanimated";
import { scheduleOnRN, scheduleOnUI } from "react-native-worklets";

import { useColors } from "@/theme";

const APPEAR_DURATION = 80;
const DURATION = 350;
const FAST = 800; // Points per second. Quick swipes count even when they're short.
const MAX_SIDEWAYS: [number, number] = [-20, 20];
const START_DISTANCE = 12;

// When each part fades, from 0 (where the mini player is) to 1 (fully open). They overlap, so that the mini player seems
// to turn into the page, and they take most of the way, so that quick swipes don't skip them.
const SHEET_FADE = [0, 0.12];
const MINI_PLAYER_FADE = [0.1, 0.55];
const PAGE_FADE = [0.3, 0.9];

type TState =
  | "idle" // There's no page.
  | "swiping" // The mini player is being swiped up.
  | "opening"
  | "open"
  | "dragging" // The page is being swiped down.
  | "closing"
  | "closed"; // The page is out of sight, but still has to be removed.

// Shared, because the mini player and the page move together.
const sheet = {
  isReady: makeMutable(false), // Whether the page is there yet, so that both can move.
  miniPlayer: makeMutable({ left: 0, top: 0, width: 0 }),
  offset: makeMutable(0),
  state: makeMutable<TState>("idle"),
};

/** Where the page ends up when it's closed. Without a mini player, it leaves the screen. */
function getBottom(height: number) {
  "worklet";
  return sheet.miniPlayer.get().top || height;
}

/** Swipes are already moving, so they only slow down. Everything else also needs to speed up. */
function slide(to: number, state: TState, isSwipe: boolean) {
  "worklet";
  const easing = isSwipe ? Easing.out(Easing.quad) : Easing.inOut(Easing.quad);
  sheet.offset.set(withTiming(to, { duration: DURATION, easing }, (finished) => {
    if (finished) sheet.state.set(state);
  }));
}

function startClosing(height: number, isSwipe: boolean) {
  "worklet";
  if (sheet.state.get() === "closing" || sheet.state.get() === "closed") return;
  sheet.state.set("closing");
  slide(getBottom(height), "closed", isSwipe);
}

/** Turns the page back into the mini player. SwipeDown calls its onClosed afterwards, so this one is only for browsers. */
export function useSlideDown(_onClosed: () => void) {
  const { height } = useWindowDimensions();
  return () => scheduleOnUI(startClosing, height, false);
}

interface TSwipeDownProps {
  children: ReactNode;
  miniPlayer: ReactNode; // A copy of what's in SwipeUp, since the real one is behind the page.
  onClosed: () => void;
}

/** A page that grows out of the mini player, and turns back into it when it's swiped down. */
export function SwipeDown({ children, miniPlayer, onClosed }: TSwipeDownProps) {
  const colors = useColors();
  const { height } = useWindowDimensions();
  const [isOpen, setIsOpen] = useState(false);
  const visibility = useSharedValue(0);
  const dragStart = useSharedValue(0);

  // Styles only follow values that they use directly, not ones inside of functions that they call.
  const progress = useDerivedValue(() => 1 - sheet.offset.get() / getBottom(height));

  const moveStyle = useAnimatedStyle(() => ({
    opacity: visibility.get(),
    transform: [{ translateY: sheet.offset.get() }],
  }));
  const sheetStyle = useAnimatedStyle(() => ({ opacity: interpolate(progress.get(), SHEET_FADE, [0, 1], "clamp") }));
  const pageStyle = useAnimatedStyle(() => ({ opacity: interpolate(progress.get(), PAGE_FADE, [0, 1], "clamp") }));
  const miniPlayerStyle = useAnimatedStyle(() => {
    const { left, width } = sheet.miniPlayer.get();
    return { left, opacity: interpolate(progress.get(), MINI_PLAYER_FADE, [1, 0], "clamp"), width };
  });

  useEffect(() => () => scheduleOnUI(reset), []);

  useEffect(() => {
    const listener = BackHandler.addEventListener("hardwareBackPress", () => {
      scheduleOnUI(startClosing, height, false);
      return true;
    });
    return () => listener.remove();
  }, [height]);

  // This also runs at the start, since a short swipe can be canceled before the page is ready.
  useAnimatedReaction(() => sheet.state.get(), (state, previous) => {
    if (state === previous) return;
    if (state === "open") scheduleOnRN(setIsOpen, true);
    if (state === "closing") scheduleOnRN(setIsOpen, false);
    if (state === "closed") {
      visibility.set(0); // The real mini player is in the same place.
      scheduleOnRN(onClosed);
    }
  });

  function setReady() {
    "worklet";
    if (sheet.isReady.get() || sheet.state.get() === "closed") return;
    if (sheet.state.get() === "idle") { // It was opened by a tap.
      sheet.offset.set(getBottom(height));
      sheet.state.set("opening");
    }
    // The cover takes a moment to show up, so this fades in over the real mini player before anything moves. Most of the
    // fade is at the end, when the cover is there.
    visibility.set(withTiming(1, { duration: APPEAR_DURATION, easing: Easing.in(Easing.cubic) }, (finished) => {
      if (!finished) return;
      sheet.isReady.set(true);
      // Quick swipes can already be over, so they look the same as a tap.
      if (sheet.state.get() === "opening") slide(0, "open", false);
    }));
  }

  const gesture = usePanGesture({
    activeOffsetY: START_DISTANCE,
    enabled: isOpen,
    failOffsetX: MAX_SIDEWAYS,
    failOffsetY: -START_DISTANCE,
    onActivate: () => {
      if (sheet.state.get() === "closing" || sheet.state.get() === "closed") return;
      dragStart.set(sheet.offset.get());
      sheet.state.set("dragging");
    },
    onUpdate: ({ translationY }) => {
      if (sheet.state.get() !== "dragging") return;
      sheet.offset.set(Math.min(getBottom(height), Math.max(0, dragStart.get() + translationY)));
    },
    onDeactivate: ({ canceled, translationY, velocityY }) => {
      if (sheet.state.get() !== "dragging") return;
      // Flicking back up means they changed their mind.
      const isFarEnough = velocityY > FAST || (translationY > height / 4 && velocityY > -FAST);
      if (!canceled && isFarEnough) startClosing(height, true);
      else slide(0, "open", true);
    },
  });
  return (
    <>
      {/* Opening and closing are animated here. This is for leaving in other ways, such as opening the show notes. */}
      <Stack.Screen options={{ animation: isOpen ? "slide_from_bottom" : "none" }} />
      <GestureDetector gesture={gesture}>
        <Animated.View onLayout={() => scheduleOnUI(setReady)} style={[{ flex: 1 }, moveStyle]}>
          {/* The same color as the mini player, which seems to grow into it. */}
          <Animated.View style={[{ backgroundColor: colors.player, inset: 0, position: "absolute" }, sheetStyle]} />
          <Animated.View style={[{ flex: 1 }, pageStyle]}>{children}</Animated.View>
          <Animated.View aria-hidden style={[{ pointerEvents: "none", position: "absolute", top: 0 }, miniPlayerStyle]}>
            {miniPlayer}
          </Animated.View>
        </Animated.View>
      </GestureDetector>
    </>
  );
}

function reset() {
  "worklet";
  sheet.isReady.set(false);
  sheet.state.set("idle");
}

interface TSwipeUpProps {
  children: ReactNode;
  onStart: () => void; // Should open a page that uses SwipeDown.
}

/** Pulls up a page that follows the finger, then opens the rest of the way or goes back down. */
export function SwipeUp({ children, onStart }: TSwipeUpProps) {
  const { height } = useWindowDimensions();
  const missed = useSharedValue(0); // How far the finger went before the page was ready.
  const ref = useAnimatedRef<View>();
  const style = useAnimatedStyle(() => {
    // It moves behind the page, so that it's already in the right place whenever the page is see-through.
    const isStill = sheet.state.get() === "idle" || sheet.state.get() === "open";
    return { transform: [{ translateY: isStill ? 0 : sheet.offset.get() - sheet.miniPlayer.get().top }] };
  });
  // It goes away when the last episode ends, which can happen during a swipe.
  useEffect(() => () => {
    sheet.miniPlayer.set({ left: 0, top: 0, width: 0 });
    sheet.state.set("idle");
  }, []);
  const gesture = usePanGesture({
    activeOffsetY: -START_DISTANCE,
    failOffsetX: MAX_SIDEWAYS,
    failOffsetY: START_DISTANCE,
    onActivate: ({ translationY }) => {
      savePlace(ref);
      missed.set(translationY);
      sheet.offset.set(sheet.miniPlayer.get().top);
      sheet.state.set("swiping");
      scheduleOnRN(onStart);
    },
    onUpdate: ({ translationY }) => {
      // Moving without the page would leave a gap below the mini player, and the page would suddenly appear in it.
      if (!sheet.isReady.get()) {
        missed.set(translationY);
        return;
      }
      sheet.offset.set(Math.max(0, sheet.miniPlayer.get().top + Math.min(0, translationY - missed.get())));
    },
    onDeactivate: ({ canceled, translationY, velocityY }) => {
      // Flicking back down means they changed their mind.
      const isFarEnough = velocityY < -FAST || (translationY < -height / 4 && velocityY < FAST);
      if (canceled || !isFarEnough) {
        startClosing(height, true);
        return;
      }
      sheet.state.set("opening");
      if (sheet.isReady.get()) slide(0, "open", true);
    },
  });
  return (
    <GestureDetector gesture={gesture}>
      {/* This part stays still, since it's used to find where the mini player normally is. */}
      <View collapsable={false} onLayout={() => scheduleOnUI(savePlace, ref)} ref={ref}>
        <Animated.View style={style}>{children}</Animated.View>
      </View>
    </GestureDetector>
  );
}

function savePlace(ref: AnimatedRef<View>) {
  "worklet";
  const place = measure(ref);
  if (place) sheet.miniPlayer.set({ left: place.pageX, top: place.pageY, width: place.width });
}
