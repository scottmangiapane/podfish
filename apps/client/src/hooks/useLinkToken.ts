import { useState } from "react";
import { Platform } from "react-native";

/** Reads the token after "#" in an invite or reset link. These links only open in a browser. */
export function useLinkToken() {
  const [token] = useState(() =>
    Platform.OS === "web" ? new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "" : "");
  return token;
}
