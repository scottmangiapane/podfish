import { QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook } from "@testing-library/react-native";
import { createElement, type ReactNode } from "react";

import { useEpisode } from "@/api/episodes";
import { queryClient } from "@/api/queryClient";
import { downloads } from "@/player/downloads";
import { session } from "@/session";
import { makeEpisode, makeTrack, server } from "@/testing/app";

function wrapper({ children }: { children: ReactNode }) {
  return createElement(QueryClientProvider, { client: queryClient }, children);
}

test("the show notes of a download stay open after it's removed, even on a reused screen", async () => {
  queryClient.setDefaultOptions({ queries: { retry: false } });
  session.setUser({ user_id: "tester", username: "tester" } as never);
  for (const id of ["a", "b"]) {
    server.replies[`/episodes/${id}`] = () => makeEpisode(id);
    downloads.start(makeTrack(id));
  }
  await new Promise(setImmediate);
  downloads.sync();
  await new Promise(setImmediate);
  server.replies = {};

  const { rerender, result, unmount } = await renderHook(({ id }: { id: string }) => useEpisode(id), { initialProps: { id: "a" }, wrapper });
  expect(result.current.data?.title).toBe("Episode a");
  await rerender({ id: "b" });
  expect(result.current.data?.title).toBe("Episode b");

  await act(async () => downloads.remove("b"));
  expect(result.current.data?.title).toBe("Episode b");
  await rerender({ id: "c" });
  expect(result.current.data).toBeUndefined();

  await unmount();
  queryClient.clear();
});
