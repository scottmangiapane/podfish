import type { TEpisode, TSaveState } from "@/api/types";

export const SKIP_BACK_SECONDS = 10;
export const SKIP_FORWARD_SECONDS = 30;

export interface TTrack {
  id: string;
  podcastId: string;
  title: string;
  podcastTitle: string;
  audioUrl: string;
  artworkUrl: string;
  duration: number; // From the feed, so it's often a little off.
  saveState?: TSaveState;
}

export function toTrack(episode: TEpisode): TTrack {
  return {
    id: episode.episode_id,
    podcastId: episode.podcast_id,
    title: episode.title,
    podcastTitle: episode.podcast_title,
    audioUrl: episode.audio_url,
    artworkUrl: episode.image_url || episode.podcast_image_url,
    duration: episode.duration,
    saveState: episode.save_state,
  };
}

export interface TPlayerStatus {
  position: number;
  duration: number;
  playing: boolean;
  loading: boolean;
  finished: boolean;
  failed: boolean; // Such as when the connection drops. It has to be loaded again.
}

/**
 * The only audio API the app may use. Nothing outside this folder should import expo-audio,
 * so a Media3 service (Android Auto) or AVPlayer (CarPlay) can replace it in one place.
 */
export interface TPlayer {
  load(track: TTrack, startAt: number, rate: number): void;
  unload(): void;
  play(): void;
  pause(): void;
  seekTo(seconds: number): void;
  setRate(rate: number): void;
  setVolume(volume: number): void; // From 0 to 1, on top of the device's own volume.
  subscribe(listener: (status: TPlayerStatus) => void): () => void;
}
