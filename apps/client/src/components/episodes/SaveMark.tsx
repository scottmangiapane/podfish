import { View } from "react-native";

import type { TSaveState } from "@/api/types";
import Icon from "@/components/Icon";
import { useCanSave } from "@/session";

const MARKS = {
  failed: { color: "danger", icon: "cloud-off", label: "Couldn't be saved on the server" },
  saved: { color: "dim", icon: "cloud-done", label: "Saved on the server" },
  waiting: { color: "dim", icon: "cloud-queue", label: "Waiting to be saved on the server" },
} as const;

interface TProps {
  state?: TSaveState; // Older downloads don't have one.
}

/** Shows whether an episode is saved on the server. */
export default function SaveMark({ state }: TProps) {
  const canSave = useCanSave();
  if (!state || (state !== "saved" && !canSave)) return null;
  const { color, icon, label } = MARKS[state];
  return <View accessibilityLabel={label} accessible><Icon color={color} name={icon} size={16} /></View>;
}
