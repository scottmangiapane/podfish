import { ScrollView } from "react-native";

import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { CATEGORIES } from "@/discover";
import { useColors, usePagePadding } from "@/theme";

interface TProps {
  onChange: (value: string) => void;
  value: string;
}

export default function CategoryRow({ onChange, value }: TProps) {
  const colors = useColors();
  const padding = usePagePadding();
  return (
    <ScrollView
      contentContainerStyle={{ gap: 8, paddingHorizontal: padding }}
      horizontal
      keyboardShouldPersistTaps="handled"
      showsHorizontalScrollIndicator={false}
      style={{ flexGrow: 0, marginHorizontal: -padding }} // Scrolls all the way to the edges.
    >
      {CATEGORIES.map((category) => {
        const selected = category.value === value;
        return (
          <Touchable
            accessibilityRole="button"
            accessibilityState={{ selected }}
            key={category.label}
            onPress={() => onChange(category.value)}
            style={{
              backgroundColor: selected ? colors.selected : colors.card,
              borderRadius: 22,
              justifyContent: "center",
              minHeight: 44,
              paddingHorizontal: 16,
            }}
          >
            <Text color={selected ? "accent" : "text"} weight="semibold">{category.label}</Text>
          </Touchable>
        );
      })}
    </ScrollView>
  );
}
