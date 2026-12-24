import { request } from "@/api/request";
import type { TEpisode } from "@/api/types";
import { oneAtATime } from "@/player/oneAtATime";
import { toTrack, type TTrack } from "@/player/Player";
import { session } from "@/session";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

// Like progress, changes apply on this device first and are sent when possible.
// Unsent ones are replayed on top of what the server has, so edits made on two
// devices are combined.

interface TChange {
  action: "append" | "insert" | "remove";
  afterId?: string; // For insert. Without one, the episode goes first.
  track: TTrack;
}

interface TSynced {
  tracks: TTrack[];
  version: number;
}

interface TSyncResponse {
  episodes: TEpisode[] | null; // null if nothing changed
  version: number;
}

const EMPTY: TSynced = { tracks: [], version: 0 };
const MAX_BATCH = 200; // The server's limit.

const store = createStore<{ tracks: TTrack[] }>({ tracks: [] });
let userId: string | undefined;
let pending: TChange[] = [];
let synced = EMPTY;

load();
session.subscribe(load);

export const queue = {
  use: store.use,

  next(): TTrack | undefined {
    return store.get().tracks[0];
  },

  /** Adds an episode, or moves it if it's already in the queue. Without afterId, it goes first. */
  insert(track: TTrack, afterId?: string) {
    if (afterId !== track.id) change([{ action: "insert", afterId, track }]);
  },

  playLast(track: TTrack) {
    const last = store.get().tracks.at(-1);
    const isQueued = store.get().tracks.some(({ id }) => id === track.id);
    if (isQueued && last) queue.insert(track, last.id);
    else change([{ action: "append", track }]);
  },

  remove(episodeId: string) {
    change(store.get().tracks.filter(({ id }) => id === episodeId).map((track) => ({ action: "remove", track })));
  },

  clear() {
    change(store.get().tracks.map((track) => ({ action: "remove", track })));
  },

  /** Never fails. Anything that couldn't be sent stays pending until the next sync. */
  sync: oneAtATime(syncOnce),

  /** Removes the current user's queue from this device. */
  forget() {
    remove(key("pending"));
    remove(key("synced"));
  },
};

function load() {
  const nextUserId = session.get().user?.user_id;
  if (nextUserId === userId) return;
  userId = nextUserId;
  pending = userId ? read<TChange[]>(key("pending"), []) : [];
  synced = userId ? read(key("synced"), EMPTY) : EMPTY;
  update();
}

function change(changes: TChange[]) {
  if (!userId || changes.length === 0) return;
  pending = [...pending, ...changes];
  write(key("pending"), pending);
  update();
  void queue.sync();
}

function update() {
  store.set({ tracks: pending.reduce(applyChange, synced.tracks) });
}

/** Has to match the server's version of this. */
function applyChange(tracks: TTrack[], { action, afterId, track }: TChange) {
  if (action === "append" && tracks.some(({ id }) => id === track.id)) return tracks;
  const others = tracks.filter(({ id }) => id !== track.id);
  if (action === "remove") return others;
  if (action === "append") return [...others, track];
  const index = others.findIndex(({ id }) => id === afterId) + 1;
  return [...others.slice(0, index), track, ...others.slice(index)];
}

async function syncOnce() {
  if (!userId) return false;
  const user = userId;
  const batch = pending.slice(0, MAX_BATCH);
  let res: TSyncResponse;
  try {
    res = await request<TSyncResponse>("/queue/sync", {
      body: {
        changes: batch.map(({ action, afterId, track }) => ({ action, after_id: afterId, episode_id: track.id })),
        version: synced.version,
      },
      method: "POST",
    });
  } catch {
    return false;
  }
  if (user !== userId) return false;
  if (!res.episodes) return false;
  pending = pending.slice(batch.length);
  synced = { tracks: res.episodes.map(toTrack), version: res.version };
  write(key("synced"), synced);
  write(key("pending"), pending);
  update();
  return pending.length > 0;
}

function key(name: string) {
  return `queue.${userId}.${name}`;
}
