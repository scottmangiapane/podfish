import { serverSource, type TSource } from "@/api/serverSource";
import type { TTrack } from "@/player/Player";

/** Where an episode's audio can come from, best first. */
export function audioSources(track: TTrack): TSource[] {
  const publisher = { uri: track.audioUrl };
  const saved = serverSource(`/episodes/${track.id}/audio`);
  if (!track.audioUrl) return [saved]; // It was imported.
  // Even if we don't know of a saved copy, there may be one by now.
  return track.saveState === "saved" ? [saved, publisher] : [publisher, saved];
}
