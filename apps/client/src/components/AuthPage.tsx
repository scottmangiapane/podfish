import type { ReactNode } from "react";
import { KeyboardAvoidingView, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Text from "@/components/Text";
import { usePageTitle } from "@/pageTitle";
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
        <View style={{ gap: 18, maxWidth: 400, width: "100%" }}>
          <View style={{ gap: 6 }}>
            <Text role="heading" size={32} weight="bold">{title}</Text>
            {subtitle && <Text color="dim" size={16}>{subtitle}</Text>}
          </View>
          {children}
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
