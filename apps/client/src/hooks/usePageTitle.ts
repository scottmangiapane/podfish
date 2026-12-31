import { useIsFocused } from "expo-router";
import { useEffect } from "react";
import { Platform } from "react-native";

/** Sets the browser tab's title while the page is showing. */
export function usePageTitle(title: string) {
  const isFocused = useIsFocused(); // Unlike useFocusEffect, it also works right after signing in.

  useEffect(() => {
    if (Platform.OS !== "web" || !isFocused) return;
    document.title = title;

    // Chrome's tab goes back to the old title if it changes just before the history does.
    // Setting the same one again does nothing, so it's cleared first.
    function repeat() {
      document.title = "";
      document.title = title;
    }
    window.addEventListener("popstate", repeat);
    return () => window.removeEventListener("popstate", repeat);
  }, [isFocused, title]);
}
