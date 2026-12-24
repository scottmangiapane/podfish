import { Pressable } from "react-native";

import Icon, { type TIconName } from "@/components/Icon";
import { useColors, type TColors } from "@/theme";

interface TProps {
  background?: keyof TColors;
  color?: keyof TColors;
  icon: TIconName;
  iconSize?: number;
  label: string;
  onPress: () => void;
  size?: number;
}

export default function IconButton({ background, color, icon, iconSize = 24, label, onPress, size = 44 }: TProps) {
  const colors = useColors();
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => ({
        alignItems: "center",
        backgroundColor: background && colors[background],
        borderRadius: size / 2,
        height: size,
        justifyContent: "center",
        opacity: pressed ? 0.6 : 1,
        width: size,
      })}
    >
      <Icon color={color} name={icon} size={iconSize} />
    </Pressable>
  );
}
