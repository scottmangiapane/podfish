import type { ReactNode } from "react";
import { Modal, Pressable, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon, { type TIconName } from "@/components/Icon";
import Text from "@/components/Text";
import { RADIUS, useColors, useIsWide, type TColors } from "@/theme";

interface TProps {
  children: ReactNode;
  onClose: () => void;
  title: string;
}

export default function Sheet({ children, onClose, title }: TProps) {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  return (
    <Modal animationType="fade" navigationBarTranslucent onRequestClose={onClose} statusBarTranslucent transparent>
      <View style={{ alignItems: "center", flex: 1, justifyContent: isWide ? "center" : "flex-end" }}>
        <Pressable
          accessibilityLabel="Close"
          accessibilityRole="button"
          onPress={onClose}
          style={{ backgroundColor: "#0009", bottom: 0, left: 0, position: "absolute", right: 0, top: 0 }}
        />
        <View
          style={{
            backgroundColor: colors.background,
            borderBottomLeftRadius: isWide ? RADIUS.large : 0,
            borderBottomRightRadius: isWide ? RADIUS.large : 0,
            borderTopLeftRadius: RADIUS.large,
            borderTopRightRadius: RADIUS.large,
            maxHeight: "80%",
            maxWidth: isWide ? 400 : undefined,
            paddingBottom: isWide ? 12 : insets.bottom + 12,
            paddingTop: 20,
            width: "100%",
          }}
        >
          <Text role="heading" size={20} style={{ paddingBottom: 8, paddingHorizontal: 20 }} weight="bold">{title}</Text>
          <ScrollView>{children}</ScrollView>
        </View>
      </View>
    </Modal>
  );
}

interface TItemProps {
  color?: keyof TColors;
  icon?: TIconName;
  label: string;
  onPress: () => void;
  selected?: boolean;
}

export function SheetItem({ color = "text", icon, label, onPress, selected = false }: TItemProps) {
  const colors = useColors();
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ selected }}
      onPress={onPress}
      style={({ pressed }) => ({
        alignItems: "center",
        backgroundColor: pressed ? colors.card : undefined,
        flexDirection: "row",
        gap: 12,
        minHeight: 48,
        paddingHorizontal: 20,
      })}
    >
      {icon && <Icon color={color} name={icon} />}
      <Text color={color} style={{ flex: 1 }} weight={selected ? "semibold" : "regular"}>{label}</Text>
      {selected && <Icon color="accent" name="check" />}
    </Pressable>
  );
}
