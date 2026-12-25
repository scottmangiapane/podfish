import { useRouter } from "expo-router";
import { useState } from "react";
import { View } from "react-native";

import { useAddPodcast } from "@/api/queries";
import Button from "@/components/Button";
import Field from "@/components/Field";
import ImportPodcasts from "@/components/ImportPodcasts";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";

export default function AddPodcast() {
  const router = useRouter();
  const [rss, setRSS] = useState("");
  const add = useAddPodcast();

  function submit() {
    if (!rss.trim()) return;
    add.mutate(rss.trim(), {
      onSuccess: (podcast) => router.replace({ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }),
    });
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
        <ImportPodcasts />
      </View>
    </Page>
  );
}
