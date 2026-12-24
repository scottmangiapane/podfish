import { useFocusEffect } from "expo-router";
import { useCallback } from "react";
import { Platform } from "react-native";

/** Sets the browser tab's title while the page is showing. */
export function usePageTitle(title: string) {
  useFocusEffect(useCallback(() => {
    if (Platform.OS === "web") document.title = title;
  }, [title]));
}
