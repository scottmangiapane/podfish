import * as DocumentPicker from "expo-document-picker";
import { File } from "expo-file-system";
import { useRouter } from "expo-router";
import { useState } from "react";
import { View } from "react-native";

import { useAddPodcast, useImportPodcasts } from "@/api/queries";
import type { TImportResult } from "@/api/types";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";

export default function AddPodcast() {
  const router = useRouter();
  const [rss, setRSS] = useState("");
  const add = useAddPodcast();
  const importFile = useImportPodcasts();

  function submit() {
    if (!rss.trim()) return;
    add.mutate(rss.trim(), {
      onSuccess: (podcast) => router.replace({ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }),
    });
  }

  async function chooseFile() {
    const result = await DocumentPicker.getDocumentAsync({ base64: false });
    if (result.canceled) return;
    const [asset] = result.assets;
    importFile.mutate(await (asset.file ?? new File(asset.uri)).text());
  }

  return (
    <Page backTo="/" title="Add a podcast">
      <Field
        hint="Paste the podcast's RSS link. Private feeds work too."
        inputMode="url"
        label="RSS feed"
        onChangeText={setRSS}
        onSubmitEditing={submit}
        placeholder="https://example.com/feed.xml"
        value={rss}
      />
      <Message error={add.error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Add podcast" loading={add.isPending} onPress={submit} />
      </View>
      <View style={{ alignItems: "flex-start", gap: 12, marginTop: 16 }}>
        <Text role="heading" size={20} weight="bold">Moving from another app?</Text>
        <Text color="dim">Export your podcasts as an OPML file, then choose it here to add them all at once.</Text>
        <Button icon="upload-file" label="Choose OPML file" loading={importFile.isPending} onPress={() => void chooseFile()} variant="secondary" />
        <Message error={importFile.error} text={importFile.data && describe(importFile.data)} />
      </View>
    </Page>
  );
}

function describe({ added, already_subscribed, invalid }: TImportResult) {
  return [
    `Added ${added} ${added === 1 ? "podcast" : "podcasts"}.`,
    already_subscribed > 0 && `You already had ${already_subscribed}.`,
    invalid > 0 && `Skipped ${invalid} with an invalid address.`,
    added > 0 && "Covers and episodes will show up over the next few minutes.",
  ].filter(Boolean).join(" ");
}
