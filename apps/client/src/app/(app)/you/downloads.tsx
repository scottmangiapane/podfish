import { useState } from "react";
import { View } from "react-native";

import Button from "@/components/Button";
import ConfirmSheet from "@/components/ConfirmSheet";
import Page from "@/components/Page";
import Text from "@/components/Text";
import TrackRow from "@/components/TrackRow";
import { formatBytes } from "@/format";
import { downloads, type TDownload } from "@/player/downloads";

export default function Downloads() {
  const items = downloads.use((state) => state.items);
  const [confirming, setConfirming] = useState(false);
  const used = items.reduce((sum, { received }) => sum + received, 0);
  const count = items.length === 1 ? "1 episode" : `${items.length} episodes`;

  function clear() {
    setConfirming(false);
    downloads.clear();
  }

  return (
    <Page backTo="/you" title="Downloads">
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
