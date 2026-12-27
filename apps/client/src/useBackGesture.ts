import { usePathname, useRouter } from "expo-router";
import { useEffect } from "react";
import { BackHandler } from "react-native";

import { SECTIONS } from "@/navigation";

/**
 * Going back from a tab's main page leads to the first tab, and from there out of the app. Other pages
 * go back to wherever they were opened. Only Android has this, since browsers have their own history.
 */
export function useBackGesture() {
  const path = usePathname();
  const router = useRouter();

  // The newest listener goes first, so adding it again for each page keeps it ahead of the router's.
  useEffect(() => {
    if (!SECTIONS.some(({ href }) => href === path)) return;
    const listener = BackHandler.addEventListener("hardwareBackPress", () => {
      if (path === "/") BackHandler.exitApp();
      else router.dismissTo("/");
      return true;
    });
    return () => listener.remove();
  }, [path, router]);
}
