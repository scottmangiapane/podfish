import type { ReactNode } from "react";
import type { StyleProp, TextStyle } from "react-native";

import Text from "@/components/Text";

interface TProps {
  children: ReactNode;
  style?: StyleProp<TextStyle>;
}

/** The small heading above part of a list. */
export default function ListHeading({ children, style }: TProps) {
  return <Text color="dim" role="heading" style={style} weight="semibold">{children}</Text>;
}
