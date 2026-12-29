import { ApiError, request } from "@/api/request";
import type { TEpisode } from "@/api/types";
import { toTrack, type TTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { read, write } from "@/storage";
import { createStore } from "@/store";

// Keeps playing the same podcast when the queue is empty. What's next is looked up while
// an episode plays, so it's ready even if the connection drops before the end.

const IDLE_MS = 3 * 60 * 60_000;
const REFRESH_MS = 15 * 60_000;

const store = createStore({ enabled: read("autoplay", true) });
let loadingId: string | undefined;
let next: { episodeId: string; loadedAt: number; tracks: TTrack[] } | undefined;
let touchedAt = 0;

export const autoplay = {
  use: store.use,

  setEnabled(enabled: boolean) {
    write("autoplay", enabled);
    store.set({ enabled });
  },

  /** Call this whenever someone uses the player. */
  touch() {
    touchedAt = Date.now();
  },

  /** Whether nobody has used the player in a while, so they may have left or fallen asleep. */
  isIdle() {
    return Date.now() - touchedAt >= IDLE_MS;
  },

  next(episodeId: string): TTrack | undefined {
    if (!store.get().enabled || next?.episodeId !== episodeId) return undefined;
    return next.tracks.find(({ id }) => !progress.get(id).played);
  },

  /** Never fails. Calling it again tries again if it couldn't connect. */
  async prepare(episodeId: string) {
    if (!store.get().enabled || loadingId === episodeId) return;
    if (next?.episodeId === episodeId && Date.now() - next.loadedAt < REFRESH_MS) return;
    loadingId = episodeId;
    const tracks = await fetchNext(episodeId);
    if (loadingId !== episodeId) return; // Something else is playing by now.
    loadingId = undefined;
    if (tracks) next = { episodeId, loadedAt: Date.now(), tracks };
  },
};

async function fetchNext(episodeId: string) {
  try {
    await progress.sync(); // The server skips what's been played, so it has to know about it first.
    return (await request<TEpisode[]>(`/episodes/${episodeId}/next`)).map(toTrack);
  } catch (error) {
    // There's nothing to play if they've unsubscribed.
    return error instanceof ApiError && error.status === 404 ? [] : undefined;
  }
}
