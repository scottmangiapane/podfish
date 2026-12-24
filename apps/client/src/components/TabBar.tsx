import { Link, usePathname, type Href } from "expo-router";
import { Pressable, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon, { type TIconName } from "@/components/Icon";
import Text from "@/components/Text";

const TABS: { href: Href; icon: TIconName; label: string }[] = [
  { href: "/", icon: "grid-view", label: "Podcasts" },
  { href: "/you", icon: "person-outline", label: "You" },
];

export default function TabBar() {
  const insets = useSafeAreaInsets();
  const inYou = usePathname().startsWith("/you");
  return (
    <View role="navigation" style={{ flexDirection: "row", paddingBottom: insets.bottom + 6, paddingTop: 6 }}>
      {TABS.map(({ href, icon, label }) => {
        const selected = inYou === (href === "/you");
        const color = selected ? "accent" : "dim";
        return (
          <Link asChild dismissTo href={href} key={label}>
            <Pressable
              accessibilityLabel={label}
              accessibilityState={{ selected }}
              style={{ alignItems: "center", flex: 1, justifyContent: "center", minHeight: 50 }}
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
