import { useState } from "react";
import { View } from "react-native";

import { useCanDiscover } from "@/api/discover";
import Button from "@/components/Button";
import Field from "@/components/Field";
import Message from "@/components/Message";
import Page from "@/components/Page";
import ImportPodcasts from "@/components/podcasts/ImportPodcasts";
import Text from "@/components/Text";
import TextLink from "@/components/TextLink";
import { useSubscribe } from "@/hooks/useSubscribe";
import { session } from "@/session";

const SETUP_URL = "https://github.com/scottmangiapane/podfish#find-podcasts";

export default function AddPodcast() {
  const canDiscover = useCanDiscover();
  const isAdmin = session.use(({ user }) => user?.is_admin ?? false);
  const [rss, setRSS] = useState("");
  const { error, isPending, subscribe } = useSubscribe();

  function submit() {
    subscribe(rss.trim());
  }

  return (
    <Page hasBack title="Add a podcast">
      <Field
        hint="Paste the podcast's RSS link. Private feeds work too."
        inputMode="url"
        label="RSS feed"
        onChangeText={setRSS}
        onSubmitEditing={submit}
        placeholder="https://example.com/feed.xml"
        value={rss}
      />
      <Message error={error} />
      <View style={{ alignItems: "flex-start" }}>
        <Button label="Add podcast" loading={isPending} onPress={submit} />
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
