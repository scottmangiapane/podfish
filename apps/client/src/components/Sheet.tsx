import type { ReactNode } from "react";
import { Modal, Pressable, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon, { type TIconName } from "@/components/Icon";
import Message from "@/components/Message";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { useNavigation } from "@/layout";
import { RADIUS, TintedContext, useColors, type TColors } from "@/theme";

interface TProps {
  children: ReactNode;
  onClose: () => void;
  title: string;
}

export default function Sheet(props: TProps) {
  return <TintedContext value={false}><Contents {...props} /></TintedContext>; // It can be opened from the player.
}

function Contents({ children, onClose, title }: TProps) {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const isWide = useNavigation() !== "tabs"; // Sideways phones have room beside it, but not above it.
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

/** For actions that keep the sheet open until they're done. */
export function SheetError({ error }: { error: unknown }) {
  if (!error) return null;
  return <View style={{ paddingHorizontal: 20, paddingVertical: 8 }}><Message error={error} /></View>;
}

interface TItemProps {
  color?: keyof TColors;
  icon?: TIconName;
  label: string;
  onPress: () => void;
  selected?: boolean;
}

export function SheetItem({ color = "text", icon, label, onPress, selected = false }: TItemProps) {
  return (
    <Touchable
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ selected }}
      onPress={onPress}
      style={{
        alignItems: "center",
        flexDirection: "row",
        gap: 12,
        minHeight: 48,
        outlineOffset: -2, // The list would cut it off.
        paddingHorizontal: 20,
      }}
    >
      {icon && <Icon color={color} name={icon} />}
      <Text color={color} style={{ flex: 1 }} weight={selected ? "semibold" : "regular"}>{label}</Text>
      {selected && <Icon color="accent" name="check" />}
    </Touchable>
  );
}
