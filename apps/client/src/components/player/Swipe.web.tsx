import type { ReactNode } from "react";

interface TProps {
  children: ReactNode;
}

// Browsers have their own swipe gestures, such as pulling down to refresh.
export function SwipeDown({ children }: TProps & { miniPlayer: ReactNode; onClosed: () => void }) {
  return children;
}

export function SwipeUp({ children }: TProps & { onStart: () => void }) {
  return children;
}

export function useSlideDown(onClosed: () => void) {
  return onClosed;
}
