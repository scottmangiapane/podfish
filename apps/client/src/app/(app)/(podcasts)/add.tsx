import { useRouter } from "expo-router";
import { useState } from "react";
import { View } from "react-native";

import { useCanDiscover } from "@/api/discover";
import { useAddPodcast } from "@/api/podcasts";
import Button from "@/components/Button";
import Field from "@/components/Field";
import ImportPodcasts from "@/components/ImportPodcasts";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";
import { session } from "@/session";

const SETUP_URL = "https://github.com/scottmangiapane/podfish#find-podcasts";

export default function AddPodcast() {
  const router = useRouter();
  const canDiscover = useCanDiscover();
  const isAdmin = session.use(({ user }) => user?.is_admin ?? false);
  const [rss, setRSS] = useState("");
  const add = useAddPodcast();

  function submit() {
    add.mutate(rss.trim(), {
      onSuccess: (podcast) => router.replace({ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }),
    });
  }

  return (
    <Page backTo={canDiscover ? "/discover" : "/"} title="Add a podcast">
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
      {isAdmin && canDiscover === false && (
        <View style={{ alignItems: "flex-start" }}>
          <Text color="dim">Want to search for podcasts instead? Your server needs a free key for that. Only admins see this.</Text>
          <TextLink href={SETUP_URL} label="How to set it up" />
        </View>
      )}
      <View style={{ alignItems: "flex-start", gap: 12, marginTop: 16 }}>
        <Text role="heading" size={20} weight="bold">Moving from another app?</Text>
        <ImportPodcasts />
      </View>
    </Page>
  );
}
