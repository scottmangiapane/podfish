import { Link, useNavigationContainerRef, useRouter, useSegments } from "expo-router";
import { useState } from "react";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon from "@/components/Icon";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { SECTIONS, type TSection } from "@/navigation";
import { useColors } from "@/theme";

interface TProps {
  vertical?: boolean;
}

export default function TabBar({ vertical = false }: TProps) {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const navigation = useNavigationContainerRef();
  const router = useRouter();
  const segments: string[] = useSegments();
  const newest = SECTIONS.find(({ group }) => segments.includes(group));
  const [current, setCurrent] = useState(newest ?? SECTIONS[0]);
  if (newest && newest !== current) setCurrent(newest); // The full-screen player isn't in a section, so this stays.

  /** The tab they're in goes to its main page. The others open where they left off. */
  function open({ group, href }: TSection) {
    if (group === current.group) router.dismissTo(href);
    else navigation.dispatch({ type: "JUMP_TO", payload: { name: group } });
  }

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
        const { href, icon, label } = section;
        const selected = section === current;
        const color = selected ? "accent" : "dim";
        return (
          <Link
            asChild
            href={href}
            key={label}
            onPress={(event) => {
              event.preventDefault();
              open(section);
            }}
          >
            <Touchable
              accessibilityLabel={label}
              accessibilityState={{ selected }}
              style={{ alignItems: "center", flex: vertical ? undefined : 1, justifyContent: "center", minHeight: 48 }}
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
