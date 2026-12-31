import { useRouter } from "expo-router";
import { useCallback } from "react";

/** Goes back, or to the home page if this is the first one that was opened, such as from a link. */
export function useGoBack() {
  const router = useRouter();
  return useCallback(() => {
    if (router.canGoBack()) router.back();
    else router.replace("/");
  }, [router]);
}
