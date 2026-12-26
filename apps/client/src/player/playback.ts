import { createExpoAudioPlayer } from "@/player/expoAudioPlayer";
import type { TTrack } from "@/player/Player";
import { progress } from "@/player/progress";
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
  rate: number;
  sleepAt: TSleepAt | null;
  volume: number;
  muted: boolean;
}

const SAVE_INTERVAL_MS = 5000;
const SYNC_INTERVAL_MS = 30_000;
const JUST_STARTED_MS = 10_000;
const player = createExpoAudioPlayer();

const savedTrack = read<TTrack | null>("playback.track", null);
let loaded = false;
let failed = false;
let lastSave = 0;
let lastSync = 0;
let startedAt = 0;
const store = createStore<TPlayback>({
  track: savedTrack,
  position: savedTrack ? progress.get(savedTrack.id).position : 0,
  duration: savedTrack?.duration ?? 0,
  playing: false,
  loading: false,
  rate: read("playback.rate", 1),
  sleepAt: null,
  volume: read("playback.volume", 1),
  muted: false,
});
player.setVolume(store.get().volume);

player.subscribe((status) => {
  if (!loaded) return;
  if (status.failed) failed = true;
  else if (status.playing) failed = false; // The lock screen's play button can recover by itself.
  const { duration, playing, sleepAt, track } = store.get();
  // Ads can make the audio longer than the feed says, so remember the real length.
  if (track && status.duration && Math.abs(status.duration - track.duration) >= 1) {
    const updated = { ...track, duration: status.duration };
    write("playback.track", updated);
    store.set({ track: updated });
  }
  if (status.finished) return finish();
  const stopped = playing && !status.playing;
  if (status.playing && !playing) markStarted();
  store.set({
    position: status.position,
    duration: status.duration || duration,
    playing: status.playing,
    loading: status.loading,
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
    const current = store.get();
    if (loaded && !failed && current.track?.id === track.id) return player.play();
    if (loaded) savePosition(current.position);
    queue.remove(track.id);
    const { position } = progress.get(track.id);
    write("playback.track", track);
    store.set({ track, position, duration: track.duration, loading: true });
    loaded = true;
    failed = false;
    markStarted();
    player.load(track, position, current.rate);
    player.play();
    sync();
  },

  toggle() {
    const { playing, track } = store.get();
    if (!track) return;
    if (!loaded || failed) return playback.playTrack(track); // Restored after a restart, or lost the connection.
    if (playing) return player.pause();
    player.play();
    sync();
  },

  skip(seconds: number) {
    playback.seekTo(store.get().position + seconds);
  },

  seekTo(seconds: number) {
    if (!store.get().track) return;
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
    if (played) queue.remove(episodeId);
    if (loaded && store.get().track?.id === episodeId) {
      if (played && store.get().playing) return finish();
      stop();
    }
    progress.save(episodeId, 0, played);
    if (store.get().track?.id === episodeId) store.set({ position: 0 });
    sync();
  },

  unload() {
    if (loaded) savePosition(store.get().position);
    stop();
    remove("playback.track");
    store.set({ track: null, position: 0, duration: 0, sleepAt: null });
  },
};

function finish() {
  const { sleepAt, track } = store.get();
  if (track) progress.save(track.id, 0, true);
  const next = queue.next();
  const isBedtime = sleepAt === "end-of-episode" || (sleepAt !== null && Date.now() >= sleepAt);
  if (next && !isBedtime) {
    // Not stopped first, because Android won't let a stopped app start again in the background.
    loaded = false;
    return playback.playTrack(next);
  }
  stop();
  store.set({ position: 0, sleepAt: null });
  sync();
}

function stop() {
  loaded = false;
  player.unload();
  store.set({ playing: false, loading: false });
}

// Waiting a little before saving gives a newer position from another device time to arrive.
function markStarted() {
  startedAt = Date.now();
  lastSave = startedAt;
}

function sync() {
  lastSync = Date.now();
  void progress.sync();
}

function savePosition(position: number) {
  const { track } = store.get();
  if (!track) return;
  lastSave = Date.now();
  progress.save(track.id, position);
}
