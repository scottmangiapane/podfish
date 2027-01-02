import { Tabs } from "expo-router";
import { useEffect } from "react";
import { Platform, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { refreshUser } from "@/api/auth";
import Sidebar from "@/components/navigation/Sidebar";
import TabBar from "@/components/navigation/TabBar";
import MiniPlayer from "@/components/player/MiniPlayer";
import PlayBar from "@/components/player/PlayBar";
import { useHasPlayBar, useNavigation } from "@/layout";
import { startSyncing } from "@/player/sync";
import { useColors } from "@/theme";

export const unstable_settings = { anchor: "(home)" };

export default function AppLayout() {
  const colors = useColors();
  const hasPlayBar = useHasPlayBar();
  const insets = useSafeAreaInsets();
  const navigation = useNavigation();

  useEffect(() => {
    // Opening without a connection is fine. Expired sessions are handled by request.
    refreshUser().catch(() => {});
  }, []);

  useEffect(() => startSyncing(), []);

  return (
    <View style={{ backgroundColor: colors.background, flex: 1 }}>
      {/* Above the tabs, which the mini player covers while it's swiped up. */}
      <View style={{ flex: 1, flexDirection: "row", zIndex: 1 }}>
        {navigation === "sidebar" && <Sidebar />}
        {navigation === "side-tabs" && <TabBar vertical />}
        <View style={{ flex: 1, ...(navigation !== "tabs" && { paddingBottom: insets.bottom, paddingRight: insets.right }) }}>
          <Tabs
            backBehavior={Platform.OS === "web" ? "history" : "firstRoute"} // Browsers go back through every page.
            screenOptions={{ headerShown: false, sceneStyle: { backgroundColor: colors.background } }}
            tabBar={() => null}
          >
            <Tabs.Screen name="(home)" />
            <Tabs.Screen name="(new)" />
            <Tabs.Screen name="(up-next)" />
            <Tabs.Screen name="(you)" />
          </Tabs>
          {!hasPlayBar && <MiniPlayer />}
        </View>
      </View>
      {hasPlayBar && <PlayBar />}
      {navigation === "tabs" && <TabBar />}
    </View>
  );
}
