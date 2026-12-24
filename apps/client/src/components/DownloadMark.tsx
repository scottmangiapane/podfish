import { View } from "react-native";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import { downloads, type TDownload } from "@/player/downloads";

/** Shows whether an episode is on this device. */
export default function DownloadMark({ episodeId }: { episodeId: string }) {
  const download = downloads.use(({ items }) => items.find(({ track }) => track.id === episodeId));
  if (!download) return null;
  const { state } = download;
  if (state === "done") {
    return <View accessibilityLabel="Downloaded" accessible><Icon color="accent" name="download-done" size={16} /></View>;
  }
  if (state === "failed") {
    return <View accessibilityLabel="Download failed" accessible><Icon color="danger" name="error-outline" size={16} /></View>;
  }
  const progress = percent(download);
  return (
    <View accessibilityLabel={`Downloading${progress && `, ${progress}`}`} accessible style={{ alignItems: "center", flexDirection: "row", gap: 2 }}>
      <Icon color="dim" name={state === "waiting" ? "schedule" : "download"} size={16} />
      {progress !== "" && <Text color="dim" size={13}>{progress}</Text>}
    </View>
  );
}

function percent({ received, total }: TDownload) {
  return total > 0 ? `${Math.floor((received / total) * 100)}%` : "";
}
