import MaterialIcons from "@expo/vector-icons/MaterialIcons";
import { Figtree_400Regular } from "@expo-google-fonts/figtree/400Regular";
import { Figtree_600SemiBold } from "@expo-google-fonts/figtree/600SemiBold";
import { Figtree_800ExtraBold } from "@expo-google-fonts/figtree/800ExtraBold";
import { QueryClientProvider } from "@tanstack/react-query";
import { useFonts } from "expo-font";
import { Stack } from "expo-router";
import { StatusBar } from "expo-status-bar";
import * as SystemUI from "expo-system-ui";
import { useEffect, useRef } from "react";
import { Platform } from "react-native";
import { GestureHandlerRootView } from "react-native-gesture-handler";

import { reset } from "@/api/auth";
import { queryClient } from "@/api/queryClient";
import { startShortcuts } from "@/player/shortcuts";
import { session } from "@/session";
import { useColors, useIsDark } from "@/theme";

export default function RootLayout() {
  const colors = useColors();
  const isDark = useIsDark();
  const userId = session.use((state) => state.user?.user_id);
  const previousUserId = useRef(userId);
  const [fontsLoaded, fontError] = useFonts({
    Figtree_400Regular,
    Figtree_600SemiBold,
    Figtree_800ExtraBold,
    ...MaterialIcons.font,
  });

  useEffect(startShortcuts, []);

  useEffect(() => {
    void SystemUI.setBackgroundColorAsync(colors.background);
    if (Platform.OS === "web") document.documentElement.style.colorScheme = isDark ? "dark" : "light";
  }, [colors, isDark]);

  useEffect(() => {
    if (previousUserId.current && previousUserId.current !== userId) reset();
    previousUserId.current = userId;
  }, [userId]);

  if (!fontsLoaded && !fontError) return null;
  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <QueryClientProvider client={queryClient}>
        <StatusBar style={isDark ? "light" : "dark"} />
        <Stack screenOptions={{ contentStyle: { backgroundColor: colors.background }, headerShown: false }}>
          <Stack.Protected guard={userId !== undefined}>
            <Stack.Screen name="(app)" />
            <Stack.Screen
              name="player"
              options={({ route }) => ({
                // Swiping up on the mini player moves it instead.
                animation: route.params && "swiping" in route.params && route.params.swiping ? "none" : "slide_from_bottom",
                contentStyle: { backgroundColor: "transparent" }, // Shows the page behind it while it's swiped away.
                presentation: Platform.OS === "web" ? "card" : "transparentModal",
              })}
            />
          </Stack.Protected>
          <Stack.Protected guard={userId === undefined}>
            <Stack.Screen name="sign-in" />
          </Stack.Protected>
          <Stack.Screen name="sign-up" />
          <Stack.Screen name="reset-password" />
        </Stack>
      </QueryClientProvider>
    </GestureHandlerRootView>
  );
}
