import { useRouter, type Href } from "expo-router";
import { useCallback } from "react";

import { useGoBack } from "@/hooks/useGoBack";

/** Closes the full-screen player, then opens a page in the tab that they were in. */
export function useLeavePlayer() {
  const goBack = useGoBack();
  const router = useRouter();
  return useCallback((href?: Href) => {
    goBack();
    if (href) router.navigate(href);
  }, [goBack, router]);
}
