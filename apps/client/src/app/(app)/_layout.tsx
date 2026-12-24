import { Tabs } from "expo-router";
import { useEffect } from "react";
import { View } from "react-native";

import { request } from "@/api/request";
import type { TUser } from "@/api/types";
import MiniPlayer from "@/components/MiniPlayer";
import PlayBar from "@/components/PlayBar";
import Sidebar from "@/components/Sidebar";
import TabBar from "@/components/TabBar";
import { startSyncing } from "@/player/sync";
import { session } from "@/session";
import { useColors, useIsWide } from "@/theme";

export default function AppLayout() {
  const colors = useColors();
  const isWide = useIsWide();

  useEffect(() => {
    // Opening without a connection is fine. Expired sessions are handled by request.
    request<TUser>("/users/me").then(session.setUser).catch(() => {});
  }, []);

  useEffect(() => startSyncing(), []);

  return (
    <View style={{ backgroundColor: colors.background, flex: 1 }}>
      <View style={{ flex: 1, flexDirection: "row" }}>
        {isWide && <Sidebar />}
        <View style={{ flex: 1 }}>
          <Tabs
            backBehavior="history" // So that going back from an episode returns to wherever it was opened.
            screenOptions={{ headerShown: false, sceneStyle: { backgroundColor: colors.background } }}
            tabBar={() => null}
          >
            <Tabs.Screen name="(podcasts)" />
            <Tabs.Screen name="new" />
            <Tabs.Screen name="up-next" />
            <Tabs.Screen name="you" />
            <Tabs.Screen name="episodes/[id]" />
          </Tabs>
        </View>
      </View>
      {isWide ? <PlayBar /> : <><MiniPlayer /><TabBar /></>}
    </View>
  );
}
