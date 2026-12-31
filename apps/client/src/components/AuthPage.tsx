import { Image } from "expo-image";
import type { ReactNode } from "react";
import { KeyboardAvoidingView, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Text from "@/components/Text";
import { usePageTitle } from "@/hooks/usePageTitle";
import { useColors } from "@/theme";

interface TProps {
  children: ReactNode;
  subtitle?: string;
  title: string;
}

export default function AuthPage({ children, subtitle, title }: TProps) {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  usePageTitle(title);
  return (
    <KeyboardAvoidingView behavior="padding" style={{ backgroundColor: colors.background, flex: 1 }}>
      <ScrollView
        contentContainerStyle={{
          alignItems: "center",
          flexGrow: 1,
          justifyContent: "center",
          paddingBottom: insets.bottom + 24,
          paddingHorizontal: 24,
          paddingTop: insets.top + 24,
        }}
        keyboardShouldPersistTaps="handled"
      >
        <View style={{ gap: 20, maxWidth: 400, width: "100%" }}>
          <View style={{ alignItems: "center", flexDirection: "row", gap: 12 }}>
            <Image source={require("@/../assets/logo.svg")} style={{ height: 48, width: 48 }} />
            <Text size={20} weight="bold">Podfish</Text>
          </View>
          <View style={{ gap: 4 }}>
            <Text role="heading" size={32} weight="bold">{title}</Text>
            {subtitle && <Text color="dim">{subtitle}</Text>}
          </View>
          {children}
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
