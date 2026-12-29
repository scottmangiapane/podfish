import { useRef, type ReactNode } from "react";
import { KeyboardAvoidingView, ScrollView, View, type ScrollViewInstance } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import BackButton from "@/components/BackButton";
import Text from "@/components/Text";
import { usePageTitle } from "@/pageTitle";
import { useScrollToTop } from "@/scrollToTop";
import { useIsWide, usePagePadding } from "@/theme";

interface THeaderProps {
  actions?: ReactNode;
  hasBack?: boolean;
  title: string;
}

export function PageHeader({ actions, hasBack, title }: THeaderProps) {
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const padding = usePagePadding();
  const paddingTop = insets.top + (isWide ? 24 : 12);
  usePageTitle(title);
  return (
    <View
      style={{
        alignItems: "center",
        flexDirection: "row",
        gap: 4,
        minHeight: paddingTop + 48 + 12, // Fits the tallest button, so titles don't move between pages.
        paddingBottom: 12,
        paddingLeft: padding,
        paddingRight: isWide ? padding : padding - 12, // Lines the icons up with the page.
        paddingTop,
      }}
    >
      {hasBack && <BackButton />}
      <Text numberOfLines={1} role="heading" size={isWide ? 32 : 28} style={{ flex: 1 }} weight="bold">{title}</Text>
      {actions}
    </View>
  );
}

interface TPageProps extends THeaderProps {
  children: ReactNode;
}

/** A scrolling page for forms and settings. */
export default function Page({ children, ...header }: TPageProps) {
  const padding = usePagePadding();
  const scroll = useRef<ScrollViewInstance>(null);
  useScrollToTop(header.hasBack ? null : scroll);
  return (
    <KeyboardAvoidingView behavior="padding" style={{ flex: 1 }}>
      <PageHeader {...header} />
      <ScrollView
        contentContainerStyle={{ gap: 20, maxWidth: 640, padding, paddingTop: 8 }}
        keyboardShouldPersistTaps="handled"
        ref={scroll}
      >
        {children}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
