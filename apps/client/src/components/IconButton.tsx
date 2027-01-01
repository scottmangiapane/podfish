import Icon, { type TIconName } from "@/components/Icon";
import Touchable from "@/components/Touchable";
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
    <Touchable
      accessibilityLabel={label}
      accessibilityRole="button"
      layerColor={background === "accent" ? "onAccent" : "text"}
      onPress={onPress}
      style={{
        alignItems: "center",
        backgroundColor: background && colors[background],
        borderRadius: size / 2,
        height: size,
        justifyContent: "center",
        width: size,
      }}
    >
      <Icon color={color} name={icon} size={iconSize} />
    </Touchable>
  );
}
