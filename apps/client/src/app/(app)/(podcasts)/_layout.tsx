import { Stack } from "expo-router";

import { useColors } from "@/theme";

export const unstable_settings = { anchor: "index" };

export default function PodcastsLayout() {
  const colors = useColors();
  return <Stack screenOptions={{ contentStyle: { backgroundColor: colors.background }, headerShown: false }} />;
}
