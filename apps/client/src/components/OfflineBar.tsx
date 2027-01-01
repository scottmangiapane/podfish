import { useRouter } from "expo-router";
import { View } from "react-native";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { connection } from "@/connection";
import { usePagePadding } from "@/layout";
import { downloads } from "@/player/downloads";
import { RADIUS, useColors } from "@/theme";

export default function OfflineBar() {
  const colors = useColors();
  const padding = usePagePadding();
  const router = useRouter();
  const hasDownloads = downloads.use(({ items }) => items.length > 0);
  const isConnected = connection.use((state) => state.isConnected);
  if (isConnected) return null;

  return (
    <View
      style={{
        alignItems: "center",
        backgroundColor: colors.card,
        borderRadius: RADIUS.medium,
        flexDirection: "row",
        gap: 12,
        marginBottom: 16,
        marginHorizontal: padding,
        minHeight: 48,
        paddingHorizontal: 16,
      }}
    >
      <Icon color="dim" name="cloud-off" size={20} />
      <Text accessibilityLiveRegion="polite" role="alert" style={{ flex: 1 }}>{"Can't connect right now"}</Text>
      {hasDownloads && (
        <Touchable
          accessibilityRole="button"
          hitSlop={8}
          onPress={() => router.push("/you/downloads", { withAnchor: true })}
          style={{ borderRadius: RADIUS.small, justifyContent: "center", marginRight: -8, minHeight: 40, paddingHorizontal: 8 }}
        >
          <Text color="accent" weight="semibold">Downloads</Text>
        </Touchable>
      )}
    </View>
  );
}
