export interface TUser {
  user_id: string;
  username: string;
  is_admin: boolean;
  created_at: string;
}

export interface TInvite {
  invite_id: string;
  created_at: string;
  expires_at: string;
}

export interface TPodcast {
  podcast_id: string;
  rss: string;
  title: string;
  author: string;
  description: string;
  image_url: string;
  last_sync_at: string | null;
  last_sync_error: string;
  hide_new: boolean;
}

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
}

export interface TEpisodeDetails extends TEpisode {
  description: string; // HTML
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
