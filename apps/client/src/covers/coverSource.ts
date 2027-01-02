import { Image } from "expo-image";

import { loadCoverColor } from "@/covers/coverColors";
import type { TTrack } from "@/player/Player";
import { serverSource } from "@/serverSource";

/** The path is of the copy on our server. The original's address only tells us when the cover changes, even if it's just a new image at the same one. */
export function coverSource(path: string, url: string, size: "large" | "small") {
  // The server ignores the version. It's for browsers and Android, which would keep showing the old image otherwise.
  const query = `v=${hash(url)}${size === "large" ? "&size=large" : ""}`;
  return { cacheKey: `${size}:${url}`, ...serverSource(`${path}?${query}`) };
}

/** The original's address can be private, so it shouldn't end up in logs. */
function hash(text: string) {
  let value = 5381;
  for (let i = 0; i < text.length; i++) value = (Math.imul(value, 33) ^ text.charCodeAt(i)) >>> 0;
  return value.toString(36);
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
