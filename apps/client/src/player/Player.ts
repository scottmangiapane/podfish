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
}

export interface TPlayerStatus {
  position: number;
  duration: number;
  playing: boolean;
  loading: boolean;
  finished: boolean;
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
  subscribe(listener: (status: TPlayerStatus) => void): () => void;
}
