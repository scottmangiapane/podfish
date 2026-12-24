import { Directory, File, Paths } from "expo-file-system";
import { Platform } from "react-native";

import type { TTrack } from "@/player/Player";
import { session } from "@/session";

/** The lock screen can't send our token, so native apps give it a file instead. */
export async function getLockScreenCover(track: TTrack) {
  if (!track.artworkUrl) return undefined;
  const { serverURL, token } = session.get();
  const url = `${serverURL}/api/v1/episodes/${track.id}/cover?size=large`;
  if (Platform.OS === "web") return url;

  try {
    const folder = new Directory(Paths.cache, "lock-screen");
    if (folder.exists) folder.delete(); // Only the latest one is needed.
    folder.create();
    const file = await File.downloadFileAsync(url, new File(folder, `${track.id}.jpg`), {
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    });
    return file.uri;
  } catch {
    return undefined; // Playing matters more than the cover.
  }
}
