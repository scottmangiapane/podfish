import { useIsFocused } from "expo-router";
import { useEffect, type RefObject } from "react";
import type { ScrollResponderType } from "react-native";

interface TScrollable {
  getScrollResponder(): ScrollResponderType | null | undefined;
}

const listeners = new Set<() => void>();

/** For when someone chooses the tab they're already in. It returns false if they aren't on the tab's main page. */
export function scrollToTop() {
  listeners.forEach((listener) => listener());
  return listeners.size > 0;
}

/** For the main page of each tab. */
export function useScrollToTop(list: RefObject<TScrollable | null> | null) {
  const isFocused = useIsFocused();

  useEffect(() => {
    if (!isFocused || !list) return;
    const listener = () => list.current?.getScrollResponder()?.scrollTo({ animated: true, y: 0 });
    listeners.add(listener);
    return () => void listeners.delete(listener);
  }, [isFocused, list]);
}
