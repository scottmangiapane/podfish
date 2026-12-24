import { AppState } from "react-native";

import { downloads } from "@/player/downloads";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";

const REFRESH_MS = 60_000;

export async function syncAll() {
  await Promise.all([progress.sync(), queue.sync()]);
}

/** Keeps this device up to date while the app is open. */
export function startSyncing() {
  void syncAll();
  downloads.sync();
  const subscription = AppState.addEventListener("change", () => {
    void syncAll();
    downloads.sync();
  });
  const timer = setInterval(() => {
    if (AppState.currentState === "active") void syncAll();
  }, REFRESH_MS);
  return () => {
    clearInterval(timer);
    subscription.remove();
  };
}
