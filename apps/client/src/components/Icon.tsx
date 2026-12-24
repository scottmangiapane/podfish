import MaterialIcons from "@expo/vector-icons/MaterialIcons";
import type { ComponentProps } from "react";

import { useColors, type TColors } from "@/theme";

export type TIconName = ComponentProps<typeof MaterialIcons>["name"];

interface TProps {
  color?: keyof TColors;
  name: TIconName;
  size?: number;
}

export default function Icon({ color = "text", name, size = 24 }: TProps) {
  return <MaterialIcons aria-hidden color={useColors()[color]} name={name} size={size} />;
}
