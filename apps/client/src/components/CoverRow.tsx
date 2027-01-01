import type { ReactNode } from "react";
import { View } from "react-native";

import Cover from "@/components/Cover";
import ProgressBar from "@/components/ProgressBar";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { RADIUS } from "@/theme";

export const COVER_ROW_HEIGHT = 80;

interface TProps {
  artworkUrl: string;
  children?: ReactNode;
  coverPath: string;
  label: string;
  mark?: ReactNode; // Goes before the subtitle.
  onPress: () => void;
  podcastTitle: string;
  progress?: number; // from 0 to 1
  subtitle: string;
  title: string;
}

/** An episode or a podcast. The children go at the end of the row. */
export default function CoverRow({ artworkUrl, children, coverPath, label, mark, onPress, podcastTitle, progress, subtitle, title }: TProps) {
  return (
    <View style={{ alignItems: "center", flexDirection: "row", gap: 12, height: COVER_ROW_HEIGHT }}>
      <Touchable
        accessibilityLabel={label}
        accessibilityRole="button"
        onPress={onPress}
        style={{
          alignItems: "center",
          borderRadius: RADIUS.medium,
          flex: 1,
          flexDirection: "row",
          gap: 12,
          margin: -8, // Makes room for the highlight without moving anything.
          padding: 8,
        }}
      >
        <Cover path={coverPath} radius="small" size={56} title={podcastTitle} url={artworkUrl} />
        <View style={{ flex: 1 }}>
          <View style={{ alignItems: "center", flexDirection: "row", gap: 4 }}>
            {mark}
            <Text color="dim" numberOfLines={1} size={14} style={{ flexShrink: 1 }}>{subtitle}</Text>
          </View>
          <Text numberOfLines={progress === undefined ? 2 : 1} style={{ lineHeight: 20 }} weight="semibold">{title}</Text>
          {progress !== undefined && (
            <View style={{ marginTop: 4 }}><ProgressBar progress={progress} /></View>
          )}
        </View>
      </Touchable>
      {children}
    </View>
  );
}
