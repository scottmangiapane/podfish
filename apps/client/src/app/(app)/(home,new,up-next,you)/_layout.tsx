import { Stack } from "expo-router";

import { useColors } from "@/theme";

export const unstable_settings = {
  anchor: "index",
  new: { anchor: "new" },
  "up-next": { anchor: "up-next" },
  you: { anchor: "you/index" },
};

/** Each tab has its own copy of this, so that it keeps its place while they're in another one. */
export default function TabLayout() {
  const colors = useColors();
  return <Stack screenOptions={{ contentStyle: { backgroundColor: colors.background }, headerShown: false }} />;
}
