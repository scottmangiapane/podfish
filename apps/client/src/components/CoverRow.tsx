import type { ReactNode } from "react";
import { Pressable, View } from "react-native";

import Cover from "@/components/Cover";
import Text from "@/components/Text";
import { useColors } from "@/theme";

export const COVER_ROW_HEIGHT = 80;

interface TProps {
  artworkUrl: string;
  children: ReactNode;
  coverPath: string;
  label: string;
  mark?: ReactNode; // Goes before the subtitle.
  onPress: () => void;
  podcastTitle: string;
  progress?: number; // from 0 to 1
  subtitle: string;
  title: string;
}

/** An episode from any podcast. The children go at the end of the row. */
export default function CoverRow({ artworkUrl, children, coverPath, label, mark, onPress, podcastTitle, progress, subtitle, title }: TProps) {
  const colors = useColors();
  return (
    <View style={{ alignItems: "center", flexDirection: "row", gap: 14, height: COVER_ROW_HEIGHT }}>
      <Pressable
        accessibilityLabel={label}
        accessibilityRole="button"
        onPress={onPress}
        style={({ pressed }) => ({ alignItems: "center", flex: 1, flexDirection: "row", gap: 14, opacity: pressed ? 0.6 : 1 })}
      >
        <Cover path={coverPath} radius={8} size={54} title={podcastTitle} url={artworkUrl} />
        <View style={{ flex: 1 }}>
          <View style={{ alignItems: "center", flexDirection: "row", gap: 4 }}>
            {mark}
            <Text color="dim" numberOfLines={1} size={13} style={{ flexShrink: 1 }}>{subtitle}</Text>
          </View>
          <Text numberOfLines={progress === undefined ? 2 : 1} size={16} style={{ lineHeight: 20 }} weight="semibold">{title}</Text>
          {progress !== undefined && (
            <View style={{ backgroundColor: colors.line, borderRadius: 2, height: 3, marginTop: 6, overflow: "hidden" }}>
              <View style={{ backgroundColor: colors.accent, height: 3, width: `${Math.min(progress, 1) * 100}%` }} />
            </View>
          )}
        </View>
      </Pressable>
      {children}
    </View>
  );
}
