export interface TUser {
  user_id: string;
  username: string;
  is_admin: boolean;
  is_trusted: boolean; // May save podcasts on the server, like admins can.
  created_at: string;
}

export interface TInvite {
  invite_id: string;
  created_at: string;
  expires_at: string;
}

export interface TPodcast {
  podcast_id: string;
  rss: string; // Empty if nobody knows it.
  title: string;
  author: string;
  description: string;
  image_url: string;
  last_sync_at: string | null;
  last_sync_error: string;
  episode_count?: number; // Older servers don't send it.
  hide_new: boolean;
  check_feed?: boolean; // Older servers don't send it, and always do.
  save_mode: TSaveMode;
}

/** A podcast from the directory. */
export interface TFoundPodcast {
  id: number; // The directory's, not ours.
  rss: string;
  title: string;
  author: string;
  image_url: string;
  cover_token: string;
}

export interface TPodcastPreview extends TFoundPodcast {
  description: string; // HTML
  episode_count: number;
  episodes: { duration: number; published_at: string | null; title: string }[]; // Only the latest.
}

/** Which episodes are saved on the server by themselves. */
export type TSaveMode = "all" | "new" | "off";
/** Whether an episode is saved on the server. */
export type TSaveState = "" | "failed" | "saved" | "waiting";

export interface TEpisode {
  episode_id: string;
  podcast_id: string;
  podcast_title: string;
  podcast_image_url: string;
  title: string;
  published_at: string;
  duration: number;
  audio_url: string;
  image_url: string;
  save_state: TSaveState;
}

export interface TPlayedEpisode extends TEpisode {
  listened_at: string;
  not_subscribed?: boolean; // Anymore. It can't be opened or played.
}

export interface TEpisodeDetails extends TEpisode {
  description: string; // HTML
  in_feed: boolean;
  is_last_copy?: boolean; // It's saved on the server, but may not be available anywhere else.
}

export interface TDevice {
  session_id: string;
  device_name: string;
  is_current: boolean;
  created_at: string;
  last_used_at: string;
}

export interface TImportResult {
  added: number;
  already_subscribed: number;
  invalid: number;
}

export interface TSaving {
  free: number; // in bytes
  podcasts: TSavedPodcast[];
  problem: string;
}

export interface TSavedPodcast {
  podcast_id: string;
  title: string;
  save_mode: TSaveMode;
  followers: number;
  saved: number;
  waiting: number;
  failed: number;
  error: string;
  bytes: number;
  removed: number; // Saved ones that may not be available anywhere else.
  check_feed: boolean;
  has_feed: boolean;
}
