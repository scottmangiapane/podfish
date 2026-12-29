import { useState } from "react";
import { TextInput, View, type TextInputProps } from "react-native";

import Text, { FONTS } from "@/components/Text";
import { RADIUS, useColors } from "@/theme";

interface TProps extends TextInputProps {
  hint?: string;
  label: string;
}

export default function Field({ hint, label, ...props }: TProps) {
  const colors = useColors();
  const [focused, setFocused] = useState(false);
  return (
    <View style={{ gap: 4 }}>
      <Text weight="semibold">{label}</Text>
      <TextInput
        accessibilityLabel={label}
        autoCapitalize="none"
        autoCorrect={false}
        onBlur={() => setFocused(false)}
        onFocus={() => setFocused(true)}
        placeholderTextColor={colors.dim}
        {...props}
        style={{
          backgroundColor: colors.background,
          borderColor: focused ? colors.accent : colors.border,
          borderRadius: RADIUS.medium,
          borderWidth: 1,
          color: colors.text,
          fontFamily: FONTS.regular,
          fontSize: 16,
          minHeight: 48,
          outlineStyle: "solid", // Browsers ignore the width without this.
          outlineWidth: 0, // The border is highlighted instead.
          paddingHorizontal: 16,
        }}
      />
      {hint && <Text color="dim" size={14}>{hint}</Text>}
    </View>
  );
}
