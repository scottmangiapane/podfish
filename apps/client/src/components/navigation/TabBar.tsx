import { Link } from "expo-router";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { useSections } from "@/hooks/useSections";
import { SECTIONS } from "@/navigation";
import { RADIUS, useColors } from "@/theme";

interface TProps {
  vertical?: boolean;
}

export default function TabBar({ vertical = false }: TProps) {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const { current, linkTo } = useSections();
  return (
    <View
      role="navigation"
      style={vertical ? {
        backgroundColor: colors.sidebar,
        gap: 12,
        justifyContent: "center",
        paddingBottom: insets.bottom,
        paddingLeft: insets.left,
        paddingTop: insets.top,
        width: insets.left + 80,
      } : { flexDirection: "row", paddingBottom: insets.bottom + 4, paddingTop: 4 }}
    >
      {SECTIONS.map((section) => {
        const { icon, label } = section;
        const selected = section === current;
        const color = selected ? "accent" : "dim";
        return (
          <Link asChild key={label} {...linkTo(section)}>
            <Touchable
              accessibilityLabel={label}
              accessibilityState={{ selected }}
              style={{
                alignItems: "center",
                borderRadius: RADIUS.medium,
                flex: vertical ? undefined : 1,
                justifyContent: "center",
                minHeight: 48,
              }}
            >
              <Icon color={color} name={icon} />
              <Text color={color} size={12} weight="semibold">{label}</Text>
            </Touchable>
          </Link>
        );
      })}
    </View>
  );
}
