import { Link, type Href } from "expo-router";
import type { ViewStyle } from "react-native";

import Text from "@/components/Text";
import Touchable from "@/components/Touchable";

interface TProps {
  href: Href;
  label: string;
  replace?: boolean; // Instead of being able to go back to this page.
  style?: ViewStyle;
}

export default function TextLink({ href, label, replace, style }: TProps) {
  return (
    <Link asChild href={href} replace={replace}>
      <Touchable feedback="fade" style={{ alignItems: "center", paddingVertical: 12, ...style }}>
        {({ hovered }) => (
          <Text color="accent" style={{ textDecorationLine: hovered ? "underline" : "none" }} weight="semibold">{label}</Text>
        )}
      </Touchable>
    </Link>
  );
}
