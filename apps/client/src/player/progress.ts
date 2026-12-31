import { request } from "@/api/request";
import { formatDuration } from "@/format";
import { oneAtATime } from "@/player/oneAtATime";
import { session } from "@/session";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

// Progress is saved on this device first and sent to the server when possible,
// so listening offline is never lost. The server keeps whichever is latest.

interface TProgress {
  duration?: number; // How long the audio really was. Feeds are often wrong, and ads can change it each time.
  played: boolean;
  position: number; // in seconds
}

interface TPending extends TProgress {
  at: number;
  listenedAt?: number; // Marking an episode as played changes the time above, but not this.
}

interface THeard {
  duration?: number;
  listenedAt?: number;
}

interface TSynced {
  episodes: Record<string, TProgress>;
  version: number;
}

interface TSyncResponse {
  changes: (TProgress & { episode_id: string })[]; // Older servers leave out the duration.
  version: number;
}

const MAX_BATCH = 200; // The server's limit.

const store = createStore<Pick<TSynced, "episodes">>({ episodes: {} });
const listeners = new Set<(episodeIds: string[]) => void>();
let userId: string | undefined;
let pending: Record<string, TPending> = {};
let version = 0;

load();
session.subscribe(load);

export const progress = {
  subscribe: store.subscribe,
  use: store.use,

  get(episodeId: string): TProgress {
    return store.get().episodes[episodeId] ?? { played: false, position: 0 };
  },

  /** What was heard is only known during playback. Without it, this keeps what was saved last time. */
  save(episodeId: string, position: number, played = false, { duration = 0, listenedAt }: THeard = {}) {
    if (!userId) return;
    const current = progress.get(episodeId);
    const next = { duration: Math.round(duration) || current.duration, played, position: Math.max(0, Math.floor(position)) };
    if (isSame(current, next)) return;
    pending[episodeId] = { ...next, at: Date.now(), listenedAt: listenedAt || pending[episodeId]?.listenedAt };
    write(key("pending"), pending);
    store.set({ episodes: { ...store.get().episodes, [episodeId]: next } });
  },

  /** Calls the listener when another device has changed something. */
  onRemoteChange(listener: (episodeIds: string[]) => void) {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  },

  /** Never fails. Anything that couldn't be sent stays pending until the next sync. */
  sync: oneAtATime(syncOnce),

  /** Removes the current user's progress from this device. */
  forget() {
    remove(key("pending"));
    remove(key("synced"));
  },
};

function load() {
  const nextUserId = session.get().user?.user_id;
  if (nextUserId === userId) return;
  userId = nextUserId;
  const synced = userId ? read<TSynced | null>(key("synced"), null) : null;
  pending = userId ? read(key("pending"), {}) : {};
  version = synced?.version ?? 0;
  const unsent = Object.entries(pending).map(([id, { duration, played, position }]) => [id, { duration, played, position }]);
  store.set({ episodes: { ...synced?.episodes, ...Object.fromEntries(unsent) } });
}

async function syncOnce() {
  if (!userId) return false;
  const user = userId;
  const batch = Object.entries(pending).slice(0, MAX_BATCH);
  let res: TSyncResponse;
  try {
    res = await request<TSyncResponse>("/progress/sync", {
      body: {
        changes: batch.map(([episode_id, { at, duration, listenedAt, played, position }]) => ({
          age_ms: age(at),
          duration,
          episode_id,
          listened_age_ms: listenedAt && age(listenedAt),
          played,
          position,
        })),
        since: version,
      },
      method: "POST",
    });
  } catch {
    return false;
  }
  if (user !== userId) return false;
  apply(res, batch);
  return batch.length === MAX_BATCH;
}

function apply(res: TSyncResponse, sent: [string, TPending][]) {
  for (const [id, { at }] of sent) {
    // It may have changed again while the request was on its way.
    if (pending[id]?.at === at) delete pending[id];
  }
  const episodes = { ...store.get().episodes };
  const changed: string[] = [];
  for (const { duration, episode_id, played, position } of res.changes) {
    const next = { duration: duration || episodes[episode_id]?.duration, played, position };
    if (pending[episode_id] || isSame(episodes[episode_id], next)) continue;
    episodes[episode_id] = next;
    changed.push(episode_id);
  }
  if (sent.length > 0 || changed.length > 0 || res.version !== version) {
    version = res.version;
    write(key("synced"), { episodes, version });
    write(key("pending"), pending);
  }
  if (changed.length === 0) return;
  store.set({ episodes });
  listeners.forEach((listener) => listener(changed));
}

function isSame(a: TProgress | undefined, b: TProgress) {
  return a?.played === b.played && a.position === b.position && (a.duration || 0) === (b.duration || 0);
}

/** The feed's duration is only for episodes that haven't been played yet. */
export function realDuration(feedDuration: number, saved: TProgress | undefined) {
  return saved?.duration || feedDuration;
}

/** Such as "Played", "12 min left", or "48 min". It's empty if nothing is known. */
export function describeTime(feedDuration: number, saved: TProgress | undefined) {
  if (saved?.played) return "Played";
  const duration = realDuration(feedDuration, saved);
  const position = saved?.position ?? 0;
  if (duration <= position) return "";
  return position > 0 ? `${formatDuration(duration - position)} left` : formatDuration(duration);
}

function age(time: number) {
  return Math.max(0, Date.now() - time);
}

function key(name: string) {
  return `progress.${userId}.${name}`;
}
