import { View } from "react-native";

import type { TSaveState } from "@/api/types";
import Icon from "@/components/Icon";
import { useCanSave } from "@/session";

/** Shows whether an episode is saved on the server. */
export default function SaveMark({ state }: { state: TSaveState }) {
  const canSave = useCanSave();
  if (state === "saved") {
    return <View accessibilityLabel="Saved on the server" accessible><Icon color="dim" name="cloud-done" size={16} /></View>;
  }
  if (state === "" || !canSave) return null;
  const failed = state === "failed";
  return (
    <View accessibilityLabel={failed ? "Couldn't be saved on the server" : "Waiting to be saved on the server"} accessible>
      <Icon color={failed ? "danger" : "dim"} name={failed ? "cloud-off" : "cloud-queue"} size={16} />
    </View>
  );
}
