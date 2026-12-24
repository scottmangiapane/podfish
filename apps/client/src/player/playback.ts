import 'expo-sqlite/localStorage/install';
import { createExpoAudioPlayer } from './expoAudioPlayer';
import type { Track } from './Player';

// Playback state lives here and in storage, never in React state, so that a car
// interface or a restarted app can resume without the UI having been open.

// expo-audio's documented maximum on Android is 2x.
export const RATES = [1, 1.25, 1.5, 1.75, 2] as const;

export interface PlaybackState {
  track: Track | null;
  position: number;
  duration: number;
  playing: boolean;
  loading: boolean;
  rate: number;
}

const SAVE_INTERVAL_MS = 5000;
const player = createExpoAudioPlayer();
const listeners = new Set<() => void>();

const track = read<Track | null>('playback.track', null);
let loaded = false;
let lastSave = 0;
let state: PlaybackState = {
  track,
  position: track ? savedPosition(track) : 0,
  duration: 0,
  playing: false,
  loading: false,
  rate: read('playback.rate', 1),
};

player.subscribe((status) => {
  const stopped = state.playing && !status.playing;
  update({
    position: status.position,
    duration: status.duration,
    playing: status.playing,
    loading: status.loading,
  });
  if (status.finished) savePosition(0);
  else if (stopped || (status.playing && Date.now() - lastSave > SAVE_INTERVAL_MS)) savePosition(status.position);
});

export const playback = {
  getState: () => state,
  subscribe(listener: () => void) {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  },

  playTrack(next: Track) {
    if (loaded && state.track && key(state.track) === key(next)) return player.play();
    if (loaded) savePosition(state.position);
    const position = savedPosition(next);
    write('playback.track', next);
    update({ track: next, position, duration: 0, loading: true });
    loaded = true;
    player.load(next, position, state.rate);
    player.play();
  },

  toggle() {
    if (!state.track) return;
    if (!loaded) return playback.playTrack(state.track); // Restored after a restart.
    if (state.playing) player.pause();
    else player.play();
  },

  skip(seconds: number) {
    if (!loaded) return;
    const end = state.duration || Infinity;
    const position = Math.min(Math.max(state.position + seconds, 0), end);
    update({ position });
    player.seekTo(position);
    savePosition(position);
  },

  setRate(rate: number) {
    write('playback.rate', rate);
    update({ rate });
    player.setRate(rate);
  },
};

function update(patch: Partial<PlaybackState>) {
  state = { ...state, ...patch };
  listeners.forEach((listener) => listener());
}

// Episode ids are only unique within a feed, so the audio URL is part of the key.
function key(track: Track) {
  return `position:${track.id}:${track.audioUrl}`;
}

function savedPosition(track: Track) {
  return read(key(track), 0);
}

function savePosition(position: number) {
  if (!state.track) return;
  lastSave = Date.now();
  write(key(state.track), position);
}

function read<T>(name: string, fallback: T): T {
  try {
    const value = globalThis.localStorage.getItem(name);
    return value === null ? fallback : (JSON.parse(value) as T);
  } catch {
    return fallback;
  }
}

function write(name: string, value: unknown) {
  globalThis.localStorage.setItem(name, JSON.stringify(value));
}
