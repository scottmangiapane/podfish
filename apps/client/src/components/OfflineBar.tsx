import { useRouter } from "expo-router";
import { Pressable, View } from "react-native";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import { connection } from "@/connection";
import { downloads } from "@/player/downloads";
import { useColors, useIsWide } from "@/theme";

export default function OfflineBar() {
  const colors = useColors();
  const isWide = useIsWide();
  const router = useRouter();
  const hasDownloads = downloads.use(({ items }) => items.length > 0);
  const isConnected = connection.use((state) => state.isConnected);
  if (isConnected) return null;

  return (
    <View
      style={{
        alignItems: "center",
        backgroundColor: colors.card,
        borderRadius: 14,
        flexDirection: "row",
        gap: 12,
        marginBottom: 16,
        marginHorizontal: isWide ? 36 : 20,
        minHeight: 48,
        paddingHorizontal: 16,
      }}
    >
      <Icon color="dim" name="cloud-off" size={20} />
      <Text accessibilityLiveRegion="polite" role="alert" style={{ flex: 1 }}>{"Can't connect right now"}</Text>
      {hasDownloads && (
        <Pressable
          accessibilityRole="button"
          hitSlop={8}
          onPress={() => router.push("/you/downloads")}
          style={({ pressed }) => ({ justifyContent: "center", minHeight: 48, opacity: pressed ? 0.7 : 1 })}
        >
          <Text color="accent" weight="semibold">Downloads</Text>
        </Pressable>
      )}
    </View>
  );
}
