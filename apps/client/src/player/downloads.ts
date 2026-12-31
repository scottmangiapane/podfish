import { AppState } from "react-native";

import { request } from "@/api/request";
import type { TEpisodeDetails } from "@/api/types";
import { saveCovers } from "@/covers/coverSource";
import { downloader, type TDownloadState, type TNativeDownload } from "@/player/downloader";
import { oneAtATime } from "@/player/oneAtATime";
import type { TTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { audioSources } from "@/player/sources";
import { session } from "@/session";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

// The downloader runs without the app, so this list catches up with it whenever the app is open.

export interface TDownload {
  episode?: TEpisodeDetails; // For reading the show notes offline.
  error?: TNativeDownload["error"];
  played: boolean;
  received: number;
  state: TDownloadState;
  total: number;
  track: TTrack;
}

const POLL_MS = 1000;

const store = createStore<{ items: TDownload[] }>({ items: [] });
let inUse: string | undefined;
let timer: ReturnType<typeof setTimeout> | undefined;
let userId: string | undefined;

load();
session.subscribe(load);
progress.subscribe(removePlayed);

export const downloads = {
  isSupported: downloader !== null,
  use: store.use,

  start(track: TTrack) {
    if (!userId || !downloader) return;
    const { played } = progress.get(track.id);
    const others = store.get().items.filter((item) => item.track.id !== track.id);
    save([{ played, received: 0, state: "waiting", total: 0, track }, ...others]);
    downloader.start(track.id, audioSources(track));
    void saveCovers(track);
    void fetchEpisodes();
    void downloads.refresh();
  },

  remove(episodeId: string) {
    save(store.get().items.filter(({ track }) => track.id !== episodeId));
    // The player may still need it. In that case it's deleted afterwards.
    if (episodeId !== inUse) downloader?.remove(episodeId);
  },

  clear() {
    store.get().items.forEach(({ track }) => downloads.remove(track.id));
  },

  /** Returns the file to play, if there is one, and keeps it until something else is opened. */
  open(episodeId: string | undefined): string | undefined {
    const previous = inUse;
    inUse = episodeId;
    if (previous && previous !== episodeId && !find(previous)) downloader?.remove(previous);
    return (episodeId && find(episodeId) && downloader?.getUri(episodeId)) || undefined;
  },

  refresh: oneAtATime(refreshOnce),

  sync() {
    void downloads.refresh();
    void fetchEpisodes();
  },

  /** Removes the current user's downloads from this device. */
  forget() {
    downloads.clear();
    remove(key());
  },
};

function load() {
  const nextUserId = session.get().user?.user_id;
  if (nextUserId === userId) return;
  userId = nextUserId;
  store.set({ items: userId ? read<TDownload[]>(key(), []) : [] });
}

async function refreshOnce() {
  clearTimeout(timer);
  if (!userId || !downloader) return false;
  const user = userId;
  const known = new Set(store.get().items.map(({ track }) => track.id));
  const found = new Map((await downloader.getAll()).map((item) => [item.id, item]));
  if (user !== userId) return false;

  const before = store.get().items;
  const after = before.flatMap((item) => known.has(item.track.id) ? update(item, found.get(item.track.id)) : item);
  const hasNewStates = after.length !== before.length || after.some(({ state }, index) => state !== before[index].state);
  if (hasNewStates) save(after);
  else if (after.some((item, index) => item !== before[index])) store.set({ items: after });
  for (const id of found.keys()) {
    if (id !== inUse && !find(id)) downloader.remove(id); // Such as those of someone who signed out.
  }

  const isBusy = after.some(({ state }) => state === "waiting" || state === "downloading");
  if (isBusy && AppState.currentState === "active") timer = setTimeout(() => void downloads.refresh(), POLL_MS);
  return false;
}

function update(item: TDownload, found: TNativeDownload | undefined): TDownload | [] {
  if (!found) {
    if (item.state === "failed") return item; // Android forgets about these after a while.
    if (item.state === "done") return []; // The file is gone.
    downloader?.start(item.track.id, audioSources(item.track));
    return item;
  }
  // Android doesn't report progress between attempts, so keep showing the latest.
  const next = {
    error: found.error ?? undefined,
    received: found.received || item.received,
    state: found.state,
    total: found.total || item.total,
  };
  const isSame = next.error === item.error && next.received === item.received
    && next.state === item.state && next.total === item.total;
  return isSame ? item : { ...item, ...next };
}

/** Finished episodes free up their space. Those that were already played stay until they're finished again. */
function removePlayed() {
  if (session.get().user?.user_id !== userId) return;
  const { items } = store.get();
  const changed = items.filter(({ played, track }) => progress.get(track.id).played !== played);
  if (changed.length === 0) return;
  save(items.map((item) => changed.includes(item) ? { ...item, played: !item.played } : item));
  changed.filter(({ played }) => !played).forEach(({ track }) => downloads.remove(track.id));
}

async function fetchEpisodes() {
  const user = userId;
  for (const { episode, track } of store.get().items) {
    if (episode) continue;
    try {
      const details = await request<TEpisodeDetails>(`/episodes/${track.id}`);
      if (user !== userId) return;
      save(store.get().items.map((item) => item.track.id === track.id ? { ...item, episode: details } : item));
    } catch {
      // Tried again on the next sync.
    }
  }
}

function find(episodeId: string) {
  return store.get().items.find(({ track }) => track.id === episodeId);
}

function save(items: TDownload[]) {
  store.set({ items });
  write(key(), items);
}

function key() {
  return `downloads.${userId}`;
}
