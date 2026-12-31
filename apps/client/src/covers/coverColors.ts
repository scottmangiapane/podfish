import { useEffect } from "react";

import { request } from "@/api/request";
import type { TTrack } from "@/player/Player";
import { session } from "@/session";
import { read, write } from "@/storage";
import { createStore } from "@/store";

const MAX_COLORS = 300;

/** By the covers' original addresses. They're kept so that the player doesn't change color after it opens. */
const store = createStore({ colors: read<Record<string, string>>("cover-colors", {}) });

session.subscribe(() => {
  if (!session.get().user) setColors({}); // The addresses say what someone listens to.
});

function setColors(colors: Record<string, string>) {
  write("cover-colors", colors);
  store.set({ colors });
}

export async function loadCoverColor({ artworkUrl, id }: TTrack) {
  if (!artworkUrl || artworkUrl in store.get().colors) return;
  try {
    const { color } = await request<{ color: string }>(`/episodes/${id}/cover/color`);
    setColors(Object.fromEntries([...Object.entries(store.get().colors), [artworkUrl, color]].slice(-MAX_COLORS)));
  } catch {
    // The player looks fine without it.
  }
}

/** The main color of a cover. It's empty while it loads, and for covers that are close to black and white. */
export function useCoverColor(track: TTrack) {
  useEffect(() => void loadCoverColor(track), [track]);
  return store.use((state) => state.colors[track.artworkUrl] ?? "");
}
