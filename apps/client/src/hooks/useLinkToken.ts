import { useEffect, useState } from "react";
import { Platform } from "react-native";

/** Reads the token after "#" in an invite or reset link. These links only open in a browser. */
export function useLinkToken() {
  const [token] = useState(() =>
    Platform.OS === "web" ? new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "" : "");

  // Browsers don't load the page again when someone opens a newer link in the same tab.
  useEffect(() => {
    if (Platform.OS !== "web") return;
    const reload = () => window.location.reload();
    window.addEventListener("hashchange", reload);
    return () => window.removeEventListener("hashchange", reload);
  }, []);

  return token;
}
