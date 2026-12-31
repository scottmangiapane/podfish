import { useMutation } from "@tanstack/react-query";
import { View } from "react-native";

import { useSubscriptions } from "@/api/podcasts";
import Button from "@/components/Button";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import ImportPodcasts from "@/components/podcasts/ImportPodcasts";
import Text from "@/components/Text";
import { exportFile } from "@/exportFile";
import { toOPML } from "@/podcasts/opml";

export default function ImportExport() {
  const query = useSubscriptions();
  const podcasts = query.data;
  const exporting = useMutation({
    mutationFn: () => exportFile("podcasts.opml", "text/x-opml", toOPML(podcasts ?? [])),
    networkMode: "always",
  });
  return (
    <Page hasBack title="Import and export">
      <View style={{ alignItems: "flex-start", gap: 12 }}>
        <Text role="heading" size={20} weight="bold">Import</Text>
        <ImportPodcasts />
      </View>
      <View style={{ alignItems: "flex-start", gap: 12, marginTop: 16 }}>
        <Text role="heading" size={20} weight="bold">Export</Text>
        <Text color="dim">
          Get a list of your podcasts as an OPML file, which most podcast apps can import. It includes the links of
          private feeds, so be careful who you share it with.
        </Text>
        {!podcasts ? <LoadStatus query={query} /> : podcasts.length === 0 ? (
          <Text color="dim">You don&apos;t have any podcasts to export yet.</Text>
        ) : (
          <Button icon="download" label="Export podcasts" loading={exporting.isPending} onPress={() => exporting.mutate()} variant="secondary" />
        )}
        <Message error={exporting.error} />
      </View>
    </Page>
  );
}
