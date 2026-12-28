import type { ReactNode } from "react";
import { View } from "react-native";

import Cover from "@/components/Cover";
import { useIsWide } from "@/theme";

interface TProps {
  children: ReactNode;
  path: string;
  title: string;
  url: string;
}

/** The top of a podcast's or an episode's page. The children go beside the cover. */
export default function CoverHeader({ children, path, title, url }: TProps) {
  const isWide = useIsWide();
  return (
    <View style={{ alignItems: "center", flexDirection: "row", gap: isWide ? 28 : 16 }}>
      <Cover path={path} raised size={isWide ? 200 : 112} title={title} url={url} />
      <View style={{ flex: 1, gap: 4 }}>{children}</View>
    </View>
  );
}
