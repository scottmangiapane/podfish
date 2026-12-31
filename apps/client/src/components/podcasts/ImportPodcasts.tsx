import { useMutation } from "@tanstack/react-query";
import * as DocumentPicker from "expo-document-picker";
import { File } from "expo-file-system";

import { useImportPodcasts } from "@/api/podcasts";
import type { TImportResult } from "@/api/types";
import Button from "@/components/Button";
import Message from "@/components/Message";
import Text from "@/components/Text";
import { formatCount } from "@/format";

export default function ImportPodcasts() {
  const importFile = useImportPodcasts();

  const chooseFile = useMutation({
    mutationFn: readChosenFile,
    networkMode: "always",
    onSuccess: (opml) => opml !== null && importFile.mutate(opml),
  });

  return (
    <>
      <Text color="dim">Export your podcasts from your other app as an OPML file, then choose it here to add them all at once.</Text>
      <Button icon="upload-file" label="Choose OPML file" loading={importFile.isPending} onPress={() => chooseFile.mutate()} variant="secondary" />
      <Message error={chooseFile.error ?? importFile.error} text={importFile.data && describe(importFile.data)} />
    </>
  );
}

/** Returns null if they changed their mind. */
async function readChosenFile() {
  try {
    const result = await DocumentPicker.getDocumentAsync({ base64: false });
    if (result.canceled) return null;
    const [asset] = result.assets;
    return await (asset.file ?? new File(asset.uri)).text();
  } catch {
    throw new Error("Couldn't read that file. Try choosing it again, or export a new one.");
  }
}

function describe({ added, already_subscribed, invalid }: TImportResult) {
  return [
    `Added ${formatCount(added, "podcast")}.`,
    already_subscribed > 0 && `You already had ${already_subscribed}.`,
    invalid > 0 && `Skipped ${invalid} with an invalid address.`,
    added > 0 && "Covers and episodes will show up over the next few minutes.",
  ].filter(Boolean).join(" ");
}
