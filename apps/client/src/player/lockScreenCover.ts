import { Directory, File, Paths } from "expo-file-system";
import { Image } from "expo-image";
import { Platform } from "react-native";

import { coverPaths, coverSource } from "@/covers/coverSource";
import type { TTrack } from "@/player/Player";

/** The lock screen can't send our token, so native apps give it a file instead. */
export async function getLockScreenCover(track: TTrack) {
  if (!track.artworkUrl) return undefined;
  const { cacheKey, headers, uri } = coverSource(coverPaths.episode(track.id), track.artworkUrl, "large");
  if (Platform.OS === "web") return uri;

  try {
    // Downloaded episodes already have it, which also works without a connection.
    const cached = await Image.getCachePathAsync(cacheKey);
    if (cached) return new File(`file://${cached}`).uri;

    const folder = new Directory(Paths.cache, "lock-screen");
    if (folder.exists) folder.delete(); // Only the latest one is needed.
    folder.create();
    const file = await File.downloadFileAsync(uri, new File(folder, `${track.id}.jpg`), { headers });
    return file.uri;
  } catch {
    return undefined; // Playing matters more than the cover.
  }
}
