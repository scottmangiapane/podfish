import { ScrollView } from "react-native";

import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { usePagePadding } from "@/layout";
import { CATEGORIES } from "@/podcasts/discover";
import { useColors } from "@/theme";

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
        const selected = category === value;
        return (
          <Touchable
            accessibilityRole="button"
            accessibilityState={{ selected }}
            key={category}
            onPress={() => onChange(category)}
            scrolls
            style={{
              backgroundColor: selected ? colors.selected : colors.card,
              borderRadius: 22,
              justifyContent: "center",
              minHeight: 44,
              outlineOffset: -2, // The list would cut it off.
              paddingHorizontal: 16,
            }}
          >
            <Text color={selected ? "accent" : "text"} weight="semibold">{category}</Text>
          </Touchable>
        );
      })}
    </ScrollView>
  );
}
