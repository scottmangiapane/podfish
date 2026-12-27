import { Image } from "expo-image";

import type { TTrack } from "@/player/Player";
import { serverSource } from "@/serverSource";

/** The path is of the copy on our server. The original's address only tells us when the cover changes. */
export function coverSource(path: string, url: string, size: "large" | "small") {
  return {
    cacheKey: `${size}:${url}`,
    ...serverSource(size === "large" ? `${path}?size=large` : path),
  };
}

/** Puts an episode's covers in the image cache, so they're there without a connection. */
export async function saveCovers({ artworkUrl, id }: TTrack) {
  if (!artworkUrl) return;
  const path = `/episodes/${id}/cover`;
  await Promise.allSettled([
    Image.loadAsync(coverSource(path, artworkUrl, "small")),
    Image.loadAsync(coverSource(path, artworkUrl, "large")),
  ]);
}
