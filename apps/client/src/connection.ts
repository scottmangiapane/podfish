import { AppState } from "react-native";

import { createStore } from "@/store";

// What matters is whether our server answers. The phone can have internet without that, and the
// other way around. The app syncs every minute, which is how it notices without being used.

const store = createStore({ isConnected: true });

export const connection = {
  get: store.get,
  subscribe: store.subscribe,
  use: store.use,

  set(isConnected: boolean) {
    // Android may cut off apps in the background, which says nothing about the connection.
    if (!isConnected && AppState.currentState === "background") return;
    if (isConnected !== store.get().isConnected) store.set({ isConnected });
  },
};
