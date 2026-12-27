import { useRouter, type Href } from "expo-router";
import { useCallback } from "react";

/** Closes the full-screen player, then opens a page in the tab that they were in. */
export function useLeavePlayer() {
  const router = useRouter();
  return useCallback((href?: Href) => {
    if (router.canGoBack()) router.back();
    else router.replace("/");
    if (href) router.navigate(href);
  }, [router]);
}
