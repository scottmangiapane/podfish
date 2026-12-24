export const SKIP_BACK_SECONDS = 15;
export const SKIP_FORWARD_SECONDS = 30;

export interface Track {
  id: string;
  title: string;
  podcastTitle: string;
  audioUrl: string;
  artworkUrl: string | null;
}

export interface PlayerStatus {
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
export interface Player {
  load(track: Track, startAt: number, rate: number): void;
  play(): void;
  pause(): void;
  seekTo(seconds: number): void;
  setRate(rate: number): void;
  subscribe(listener: (status: PlayerStatus) => void): () => void;
}
