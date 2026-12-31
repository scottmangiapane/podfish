import { autoplay } from "@/player/autoplay";
import { createExpoAudioPlayer } from "@/player/expoAudioPlayer";
import type { TTrack } from "@/player/Player";
import { progress, realDuration } from "@/player/progress";
import { queue } from "@/player/queue";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

// Playback state lives here and in storage, never in React state, so that a car
// interface or a restarted app can resume without the UI having been open.

// expo-audio's documented maximum on Android is 2x.
export const RATES = [1, 1.25, 1.5, 1.75, 2] as const;
export const SLEEP_MINUTES = [15, 30, 45, 60] as const;

type TSleepAt = number | "end-of-episode"; // Numbers are times, in milliseconds.

interface TPlayback {
  track: TTrack | null;
  position: number;
  duration: number;
  playing: boolean;
  loading: boolean;
  failed: boolean; // Such as when the connection drops. Pressing play tries again.
  rate: number;
  sleepAt: TSleepAt | null;
  volume: number;
  muted: boolean;
}

const SAVE_INTERVAL_MS = 5000;
const SYNC_INTERVAL_MS = 30_000;
const JUST_STARTED_MS = 10_000;
const CREDITS_SECONDS = 30;
const MIN_HEARD_MS = 30_000; // Before it counts as listening, so pressing the wrong one doesn't.
const player = createExpoAudioPlayer();

const savedTrack = read<TTrack | null>("playback.track", null);
let loaded = false;
let paused = false; // By someone, instead of while it loads.
let duration = 0; // From the audio itself, once it has loaded.
let heardMs = 0;
let heardAt = 0; // When it was last playing.
let lastSave = 0;
let lastSync = 0;
let startedAt = 0;
const store = createStore<TPlayback>({
  track: savedTrack,
  position: savedTrack ? progress.get(savedTrack.id).position : 0,
  duration: durationOf(savedTrack),
  playing: false,
  loading: false,
  failed: false,
  rate: read("playback.rate", 1),
  sleepAt: null,
  volume: read("playback.volume", 1),
  muted: false,
});
player.setVolume(store.get().volume);

player.subscribe((status) => {
  if (!loaded) return;
  const { playing, sleepAt } = store.get();
  // The lock screen's play button can recover by itself.
  const failed = status.failed || (store.get().failed && !status.playing);
  duration = status.duration || duration;
  if (playing) heardMs += Date.now() - heardAt;
  if (playing || status.playing) heardAt = Date.now();
  if (status.finished) {
    heardMs = Math.max(heardMs, MIN_HEARD_MS); // Some episodes are short.
    return finish();
  }
  const stopped = playing && !status.playing;
  if (stopped && !status.loading) paused = true;
  if (status.playing && !playing) {
    markStarted();
    if (paused) autoplay.touch(); // This also notices the lock screen and headphones.
    paused = false;
  }
  store.set({
    position: status.position,
    duration: duration || store.get().duration,
    playing: status.playing,
    loading: status.loading,
    failed,
  });
  if (stopped || (status.playing && Date.now() - lastSave > SAVE_INTERVAL_MS)) savePosition(status.position);
  if (stopped || (status.playing && Date.now() - lastSync > SYNC_INTERVAL_MS)) sync();

  // Checked here because timers aren't reliable while the screen is off.
  if (typeof sleepAt === "number" && Date.now() >= sleepAt) {
    store.set({ sleepAt: null });
    // If it ran out while paused, pressing play shouldn't pause again.
    if (playing) player.pause();
  }
});

progress.onRemoteChange((episodeIds) => {
  const { playing, track } = store.get();
  if (!track || !episodeIds.includes(track.id)) return;
  // Pressing play right after opening the app shouldn't miss where another device left off.
  if (playing && Date.now() - startedAt > JUST_STARTED_MS) return;
  const { position } = progress.get(track.id);
  store.set({ position });
  if (loaded) player.seekTo(position);
});

export const playback = {
  get: store.get,
  use: store.use,

  playTrack(track: TTrack) {
    autoplay.touch();
    const current = store.get();
    if (loaded && !current.failed && current.track?.id === track.id) return player.play();
    if (current.track?.id !== track.id) leave();
    else if (loaded) savePosition(current.position);
    start(track);
  },

  toggle() {
    const { failed, playing, track } = store.get();
    if (!track) return;
    if (!loaded || failed) return playback.playTrack(track); // Restored after a restart, or lost the connection.
    autoplay.touch();
    if (playing) return player.pause();
    player.play();
    sync();
  },

  skip(seconds: number) {
    playback.seekTo(store.get().position + seconds);
  },

  seekTo(seconds: number) {
    if (!store.get().track) return;
    autoplay.touch();
    const position = Math.min(Math.max(seconds, 0), store.get().duration || Infinity);
    store.set({ position });
    if (loaded) player.seekTo(position);
    savePosition(position);
  },

  setRate(rate: number) {
    write("playback.rate", rate);
    store.set({ rate });
    player.setRate(rate);
  },

  setVolume(volume: number) {
    write("playback.volume", volume);
    store.set({ muted: false, volume });
    player.setVolume(volume);
  },

  setMuted(muted: boolean) {
    store.set({ muted });
    player.setVolume(muted ? 0 : store.get().volume);
  },

  setSleepTimer(timer: number | "end-of-episode" | null) {
    store.set({ sleepAt: typeof timer === "number" ? Date.now() + timer * 60_000 : timer });
  },

  setPlayed(episodeId: string, played: boolean) {
    const { playing, track } = store.get();
    const isCurrent = track?.id === episodeId;
    if (played) queue.remove(episodeId);
    if (played && isCurrent) return finish(playing);
    if (loaded && isCurrent) stop();
    progress.save(episodeId, 0, played);
    if (isCurrent) store.set({ position: 0 });
    sync();
  },

  unload() {
    if (loaded) leave();
    stop();
    setTrack(null);
    store.set({ sleepAt: null });
  },
};

function start(track: TTrack) {
  queue.remove(track.id);
  setTrack(track);
  store.set({ failed: false, loading: true });
  loaded = true;
  paused = false;
  markStarted();
  player.load(track, store.get().position, store.get().rate);
  player.play();
  sync();
}

/** Moves on to the next episode. If it shouldn't start playing, it's ready for later. */
function finish(keepPlaying = true) {
  const { sleepAt, track } = store.get();
  if (track) progress.save(track.id, 0, true, heard());
  const queued = queue.next();
  const next = queued ?? (track && keepPlaying ? autoplay.next(track.id) : undefined);
  const isBedtime = sleepAt === "end-of-episode" || (sleepAt !== null && Date.now() >= sleepAt);
  if (next && keepPlaying && !isBedtime && (queued || !autoplay.isIdle())) {
    // Not stopped first, because Android won't let a stopped app start again in the background.
    return start(next);
  }
  stop();
  if (queued) queue.remove(queued.id);
  setTrack(next ?? null);
  store.set({ sleepAt: null });
  sync();
}

/** Saves where someone was before they moved on. If only the credits were left, they're done with it. */
function leave() {
  const { position, track } = store.get();
  if (!track) return;
  const length = duration || progress.get(track.id).duration || 0; // The feed's isn't reliable enough for this.
  const left = length - position;
  // The last part is for short episodes.
  if (length > 0 && position > 0 && left <= CREDITS_SECONDS && left <= length * 0.05) progress.save(track.id, 0, true, heard());
  else if (loaded) savePosition(position);
}

function setTrack(track: TTrack | null) {
  if (track) write("playback.track", track);
  else remove("playback.track");
  duration = 0;
  heardMs = 0;
  heardAt = Date.now();
  store.set({ track, position: track ? progress.get(track.id).position : 0, duration: durationOf(track) });
}

function heard() {
  return { duration, listenedAt: heardMs >= MIN_HEARD_MS ? heardAt : undefined };
}

function durationOf(track: TTrack | null) {
  return track ? realDuration(track.duration, progress.get(track.id)) : 0;
}

function stop() {
  loaded = false;
  player.unload();
  store.set({ playing: false, loading: false, failed: false });
}

// Waiting a little before saving gives a newer position from another device time to arrive.
function markStarted() {
  startedAt = Date.now();
  lastSave = startedAt;
}

function sync() {
  lastSync = Date.now();
  void progress.sync();
  const { track } = store.get();
  if (loaded && track) void autoplay.prepare(track.id);
}

function savePosition(position: number) {
  const { track } = store.get();
  if (!track) return;
  lastSave = Date.now();
  progress.save(track.id, position, false, heard());
}
