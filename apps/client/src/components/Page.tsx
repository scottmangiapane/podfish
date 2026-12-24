import { useRouter, type Href } from "expo-router";
import type { ReactNode } from "react";
import { KeyboardAvoidingView, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import IconButton from "@/components/IconButton";
import Text from "@/components/Text";
import { usePageTitle } from "@/pageTitle";
import { useIsWide } from "@/theme";

interface THeaderProps {
  actions?: ReactNode;
  backTo?: Href;
  title: string;
}

export function PageHeader({ actions, backTo, title }: THeaderProps) {
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const router = useRouter();
  usePageTitle(title);
  return (
    <View
      style={{
        alignItems: "center",
        flexDirection: "row",
        gap: 4,
        minHeight: 44,
        paddingBottom: 12,
        paddingLeft: isWide ? 36 : backTo ? 8 : 20,
        paddingRight: isWide ? 36 : 8,
        paddingTop: insets.top + (isWide ? 24 : 12),
      }}
    >
      {backTo && <IconButton icon="arrow-back" label="Back" onPress={() => router.dismissTo(backTo)} />}
      <Text numberOfLines={1} role="heading" size={isWide ? 34 : 28} style={{ flex: 1 }} weight="bold">{title}</Text>
      {actions}
    </View>
  );
}

interface TPageProps extends THeaderProps {
  children: ReactNode;
}

/** A scrolling page for forms and settings. */
export default function Page({ children, ...header }: TPageProps) {
  const isWide = useIsWide();
  return (
    <KeyboardAvoidingView behavior="padding" style={{ flex: 1 }}>
      <PageHeader {...header} />
      <ScrollView
        contentContainerStyle={{ gap: 20, maxWidth: 640, padding: isWide ? 36 : 20, paddingTop: 8 }}
        keyboardShouldPersistTaps="handled"
      >
        {children}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
