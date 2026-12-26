import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

import type { TUser } from "@/api/types";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

interface TSession {
  serverURL: string;
  token: string | null; // Always null on web, which uses a cookie instead.
  user: TUser | null;
}

const isWeb = Platform.OS === "web";

const store = createStore<TSession>({
  serverURL: isWeb ? webServerURL() : read("session.server_url", ""),
  token: isWeb ? null : SecureStore.getItem("token"),
  // Remembering the user lets the app open without a connection.
  user: read<TUser | null>("session.user", null),
});

export const session = {
  get: store.get,
  subscribe: store.subscribe,
  use: store.use,

  setServerURL(serverURL: string) {
    write("session.server_url", serverURL);
    store.set({ serverURL });
  },

  start(user: TUser, token?: string) {
    if (token) SecureStore.setItem("token", token);
    session.setUser(user);
    store.set({ token: token ?? null });
  },

  setUser(user: TUser) {
    write("session.user", user);
    store.set({ user });
  },

  clear() {
    remove("session.user");
    if (!isWeb) void SecureStore.deleteItemAsync("token");
    store.set({ token: null, user: null });
  },
};

/** Whether they may choose what's saved on the server. */
export function useCanSave() {
  return session.use(({ user }) => Boolean(user?.is_admin || user?.is_trusted));
}

// The API serves the web app, so they only have different addresses in development.
function webServerURL() {
  return process.env.EXPO_PUBLIC_SERVER_URL ?? (__DEV__ ? "http://localhost:8080" : "");
}
