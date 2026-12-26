import type { ReactNode } from "react";

interface TProps {
  children: ReactNode;
  onSwipe: () => void;
}

// Browsers have their own swipe gestures, such as pulling down to refresh.
export function SwipeDown({ children }: TProps) {
  return children;
}

export function SwipeUp({ children }: TProps) {
  return children;
}
