import { Link, usePathname } from "expo-router";
import { Pressable, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import { currentSection, SECTIONS } from "@/navigation";

export default function TabBar() {
  const insets = useSafeAreaInsets();
  const current = currentSection(usePathname());
  return (
    <View role="navigation" style={{ flexDirection: "row", paddingBottom: insets.bottom + 4, paddingTop: 4 }}>
      {SECTIONS.map(({ href, icon, label }) => {
        const selected = href === current;
        const color = selected ? "accent" : "dim";
        return (
          <Link asChild dismissTo href={href} key={label}>
            <Pressable
              accessibilityLabel={label}
              accessibilityState={{ selected }}
              style={{ alignItems: "center", flex: 1, justifyContent: "center", minHeight: 48 }}
            >
              <Icon color={color} name={icon} />
              <Text color={color} size={12} weight="semibold">{label}</Text>
            </Pressable>
          </Link>
        );
      })}
    </View>
  );
}
