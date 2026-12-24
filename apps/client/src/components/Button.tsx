import { ActivityIndicator, Pressable } from "react-native";

import Icon, { type TIconName } from "@/components/Icon";
import Text from "@/components/Text";
import { useColors } from "@/theme";

interface TProps {
  icon?: TIconName;
  label: string;
  loading?: boolean;
  onPress: () => void;
  variant?: "primary" | "secondary" | "danger";
}

export default function Button({ icon, label, loading = false, onPress, variant = "primary" }: TProps) {
  const colors = useColors();
  const color = variant === "primary" ? "onAccent" : variant === "danger" ? "danger" : "text";
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ busy: loading, disabled: loading }}
      disabled={loading}
      onPress={onPress}
      style={({ pressed }) => ({
        alignItems: "center",
        backgroundColor: variant === "primary" ? colors.accent : colors.card,
        borderRadius: 24,
        flexDirection: "row",
        gap: 8,
        justifyContent: "center",
        minHeight: 48,
        opacity: pressed || loading ? 0.7 : 1,
        paddingHorizontal: 20,
      })}
    >
      {loading && <ActivityIndicator color={colors[color]} size="small" />}
      {icon && !loading && <Icon color={color} name={icon} size={20} />}
      <Text color={color} size={16} weight="semibold">{label}</Text>
    </Pressable>
  );
}
