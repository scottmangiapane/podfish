import { createExpoAudioPlayer } from "@/player/expoAudioPlayer";
import type { TTrack } from "@/player/Player";
import { read, remove, write } from "@/storage";
import { createStore } from "@/store";

// Playback state lives here and in storage, never in React state, so that a car
// interface or a restarted app can resume without the UI having been open.

// expo-audio's documented maximum on Android is 2x.
export const RATES = [1, 1.25, 1.5, 1.75, 2] as const;
export const SLEEP_MINUTES = [15, 30, 45, 60] as const;

interface TPlayback {
  track: TTrack | null;
  position: number;
  duration: number;
  playing: boolean;
  loading: boolean;
  rate: number;
  sleepAt: number | null;
}

const SAVE_INTERVAL_MS = 5000;
const player = createExpoAudioPlayer();

const savedTrack = read<TTrack | null>("playback.track", null);
let loaded = false;
let lastSave = 0;
const store = createStore<TPlayback>({
  track: savedTrack,
  position: savedTrack ? savedPosition(savedTrack.id) : 0,
  duration: savedTrack?.duration ?? 0,
  playing: false,
  loading: false,
  rate: read("playback.rate", 1),
  sleepAt: null,
});

player.subscribe((status) => {
  const { duration, playing, sleepAt, track } = store.get();
  // Ads can make the audio longer than the feed says, so remember the real length.
  if (track && status.duration && Math.abs(status.duration - track.duration) >= 1) {
    const updated = { ...track, duration: status.duration };
    write("playback.track", updated);
    store.set({ track: updated });
  }
  const stopped = playing && !status.playing;
  store.set({
    position: status.position,
    duration: status.duration || duration,
    playing: status.playing,
    loading: status.loading,
  });
  if (status.finished) savePosition(0);
  else if (stopped || (status.playing && Date.now() - lastSave > SAVE_INTERVAL_MS)) savePosition(status.position);

  // Checked here because timers aren't reliable while the screen is off.
  if (sleepAt !== null && Date.now() >= sleepAt) {
    store.set({ sleepAt: null });
    // If it ran out while paused, pressing play shouldn't pause again.
    if (playing) player.pause();
  }
});

export const playback = {
  get: store.get,
  use: store.use,
  savedPosition,

  playTrack(track: TTrack) {
    const current = store.get();
    if (loaded && current.track?.id === track.id) return player.play();
    if (loaded) savePosition(current.position);
    const position = savedPosition(track.id);
    write("playback.track", track);
    store.set({ track, position, duration: track.duration, loading: true });
    loaded = true;
    player.load(track, position, current.rate);
    player.play();
  },

  toggle() {
    const { playing, track } = store.get();
    if (!track) return;
    if (!loaded) return playback.playTrack(track); // Restored after a restart.
    if (playing) player.pause();
    else player.play();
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

  setSleepTimer(minutes: number | null) {
    store.set({ sleepAt: minutes === null ? null : Date.now() + minutes * 60_000 });
  },

  unload() {
    if (loaded) savePosition(store.get().position);
    loaded = false;
    player.unload();
    remove("playback.track");
    store.set({ track: null, position: 0, duration: 0, playing: false, loading: false, sleepAt: null });
  },
};

function savedPosition(trackId: string) {
  return read(`position:${trackId}`, 0);
}

function savePosition(position: number) {
  const { track } = store.get();
  if (!track) return;
  lastSave = Date.now();
  write(`position:${track.id}`, position);
}
