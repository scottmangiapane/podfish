import { Text as NativeText, type TextProps } from "react-native";

import { useColors, type TColors } from "@/theme";

export const FONTS = {
  regular: "Figtree_400Regular",
  semibold: "Figtree_600SemiBold",
  bold: "Figtree_800ExtraBold",
};

interface TProps extends TextProps {
  color?: keyof TColors;
  size?: 12 | 14 | 16 | 20 | 24 | 28 | 32 | 40;
  weight?: keyof typeof FONTS;
}

export default function Text({ color = "text", size = 16, style, weight = "regular", ...props }: TProps) {
  const colors = useColors();
  return (
    <NativeText
      {...props}
      style={[{ color: colors[color], fontFamily: FONTS[weight], fontSize: size, lineHeight: size * 1.35 }, style]}
    />
  );
}
