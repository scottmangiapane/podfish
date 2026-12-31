import { Image } from "expo-image";

import { loadCoverColor } from "@/covers/coverColors";
import type { TTrack } from "@/player/Player";
import { serverSource } from "@/serverSource";

/** The path is of the copy on our server. The original's address only tells us when the cover changes, even if it's just a new image at the same one. */
export function coverSource(path: string, url: string, size: "large" | "small") {
  return {
    cacheKey: `${size}:${url}`,
    ...serverSource(size === "large" ? `${path}?size=large` : path),
  };
}

/** Keeps an episode's covers and their color, so they're there without a connection. */
export async function saveCovers(track: TTrack) {
  const { artworkUrl, id } = track;
  if (!artworkUrl) return;
  const path = `/episodes/${id}/cover`;
  await Promise.allSettled([
    loadCoverColor(track),
    Image.loadAsync(coverSource(path, artworkUrl, "small")),
    Image.loadAsync(coverSource(path, artworkUrl, "large")),
  ]);
}
