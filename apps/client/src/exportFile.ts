import { File, Paths } from "expo-file-system";
import { shareAsync } from "expo-sharing";
import { Platform } from "react-native";

/** Opens the share menu, or downloads the file in browsers. */
export async function exportFile(name: string, type: string, content: string) {
  if (Platform.OS !== "web") {
    const file = new File(Paths.cache, name); // Left there afterwards, because the other app may still be reading it.
    file.write(content);
    await shareAsync(file.uri, { mimeType: type });
    return;
  }
  const url = URL.createObjectURL(new Blob([content], { type }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 60_000); // Some browsers are still reading it after the click.
}
