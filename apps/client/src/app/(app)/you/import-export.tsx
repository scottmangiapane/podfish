import { useMutation } from "@tanstack/react-query";
import { View } from "react-native";

import { useSubscriptions } from "@/api/queries";
import Button from "@/components/Button";
import ImportPodcasts from "@/components/ImportPodcasts";
import Message from "@/components/Message";
import Page from "@/components/Page";
import Text from "@/components/Text";
import { toOPML } from "@/opml";
import { saveFile } from "@/saveFile";

export default function ImportExport() {
  const { data: podcasts, error } = useSubscriptions();
  const save = useMutation({
    mutationFn: () => saveFile("podcasts.opml", "text/x-opml", toOPML(podcasts ?? [])),
    networkMode: "always",
  });
  return (
    <Page backTo="/you" title="Import and export">
      <View style={{ alignItems: "flex-start", gap: 12 }}>
        <Text role="heading" size={20} weight="bold">Import</Text>
        <ImportPodcasts />
      </View>
      <View style={{ alignItems: "flex-start", gap: 12, marginTop: 16 }}>
        <Text role="heading" size={20} weight="bold">Export</Text>
        <Text color="dim">
          Save a list of your podcasts as an OPML file, which most podcast apps can import. It includes the links of
          private feeds, so be careful who you share it with.
        </Text>
        {podcasts?.length === 0 ? (
          <Text>You don&apos;t have any podcasts to export yet.</Text>
        ) : (
          podcasts && <Button icon="download" label="Export podcasts" loading={save.isPending} onPress={() => save.mutate()} variant="secondary" />
        )}
        <Message error={save.error ?? (podcasts ? undefined : error)} text={save.data ? "Exported your podcasts." : undefined} />
      </View>
    </Page>
  );
}
