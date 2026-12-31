import { useState } from "react";
import { View } from "react-native";

import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import TrackRow from "@/components/episodes/TrackRow";
import Page from "@/components/Page";
import Text from "@/components/Text";
import { formatBytes, formatCount } from "@/format";
import { downloads, type TDownload } from "@/player/downloads";

export default function Downloads() {
  const items = downloads.use((state) => state.items);
  const [confirming, setConfirming] = useState(false);
  const used = items.reduce((sum, { received }) => sum + received, 0);
  const count = formatCount(items.length, "episode");

  function clear() {
    setConfirming(false);
    downloads.clear();
  }

  return (
    <Page hasBack title="Downloads">
      <Text color="dim">
        {items.length > 0
          ? `${count}, ${formatBytes(used)}. Episodes are removed once you finish them.`
          : "Choose \"Download\" in an episode's options to listen without a connection."}
      </Text>
      {items.length > 0 && (
        <>
          <View>
            {items.map((item) => (
              <View key={item.track.id}>
                <TrackRow track={item.track} />
                {item.state === "failed" && <Text color="danger" size={14} style={{ paddingBottom: 8 }}>{explain(item)}</Text>}
              </View>
            ))}
          </View>
          <View style={{ alignItems: "flex-start" }}>
            <Button icon="delete-outline" label="Remove all" onPress={() => setConfirming(true)} variant="secondary" />
          </View>
        </>
      )}
      {confirming && (
        <ConfirmSheet
          icon="delete-outline"
          label="Remove all"
          onCancel={() => setConfirming(false)}
          onConfirm={clear}
          title={`Remove ${count}?`}
        />
      )}
    </Page>
  );
}

function explain({ error }: TDownload) {
  return error === "space" ? "There isn't enough space on this device." : "The podcast's server didn't send this episode.";
}
