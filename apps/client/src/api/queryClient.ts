import { focusManager, QueryClient, type Query } from "@tanstack/react-query";
import { AppState, Platform } from "react-native";

import { ApiError } from "@/api/request";
import { connection } from "@/connection";

export const queryClient = new QueryClient({
  defaultOptions: {
    // Otherwise, requests wait for the browser to go online instead of failing. See connection.ts for how we decide.
    mutations: { networkMode: "always" },
    queries: {
      networkMode: "always",
      refetchOnReconnect: true,
      retry: (count, error) => count < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      staleTime: 60_000,
    },
  },
});

// Browsers already reload old or failed pages when someone comes back to them.
if (Platform.OS !== "web") {
  AppState.addEventListener("change", (state) => focusManager.setFocused(state === "active"));
}

// Pages that couldn't load try again by themselves.
connection.subscribe(() => {
  if (!connection.get().isConnected) return;
  void queryClient.refetchQueries({ predicate: isUnanswered, type: "active" });
});

/** Reloads everything whose key starts with one of these. */
export function refresh(...keys: string[]) {
  return Promise.all(keys.map((key) => queryClient.invalidateQueries({ queryKey: [key] })));
}

function isUnanswered({ state: { error } }: Query) {
  return error instanceof ApiError && error.status === 0;
}
