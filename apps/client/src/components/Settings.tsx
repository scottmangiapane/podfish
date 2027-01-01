import { Link, type Href } from "expo-router";
import { Children, type ReactNode } from "react";
import { View } from "react-native";

import Icon from "@/components/Icon";
import ListHeading from "@/components/ListHeading";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { RADIUS, useColors } from "@/theme";

interface TSectionProps {
  children: ReactNode;
  title: string;
}

export function SettingsSection({ children, title }: TSectionProps) {
  const colors = useColors();
  return (
    <View style={{ gap: 8 }}>
      <ListHeading>{title}</ListHeading>
      <View style={{ backgroundColor: colors.card, borderRadius: RADIUS.medium }}>
        {Children.toArray(children).map((child, index) => (
          <View key={index} style={{ borderColor: colors.line, borderTopWidth: index > 0 ? 1 : 0 }}>{child}</View>
        ))}
      </View>
    </View>
  );
}

interface TRowProps {
  children?: ReactNode;
  detail?: string;
  label: string;
}

export function SettingsRow({ children, detail, label }: TRowProps) {
  return (
    <View style={{ alignItems: "center", flexDirection: "row", gap: 12, minHeight: 56, paddingHorizontal: 16, paddingVertical: 4 }}>
      <View style={{ flex: 1 }}>
        <Text>{label}</Text>
        {detail && <Text color="dim" size={14}>{detail}</Text>}
      </View>
      {children}
    </View>
  );
}

interface TLinkProps {
  href: Href;
  label: string;
}

export function SettingsLink({ href, label }: TLinkProps) {
  return (
    <Link asChild href={href}>
      <Touchable accessibilityLabel={label} scrolls style={{ borderRadius: RADIUS.medium }}>
        <SettingsRow label={label}><Icon color="dim" name="chevron-right" /></SettingsRow>
      </Touchable>
    </Link>
  );
}
