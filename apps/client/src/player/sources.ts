import type { TTrack } from "@/player/Player";
import { session } from "@/session";

export interface TSource {
  headers?: Record<string, string>;
  uri: string;
}

/** Where an episode's audio can come from, best first. */
export function audioSources(track: TTrack): TSource[] {
  const { serverURL, token } = session.get();
  const publisher = { uri: track.audioUrl };
  const saved = {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    uri: `${serverURL}/api/v1/episodes/${track.id}/audio`,
  };
  // Even if we don't know of a saved copy, there may be one by now.
  return track.saveState === "saved" ? [saved, publisher] : [publisher, saved];
}
