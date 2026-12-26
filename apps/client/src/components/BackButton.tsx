import { View } from "react-native";

import IconButton from "@/components/IconButton";

export default function BackButton({ onPress }: { onPress: () => void }) {
  return (
    <View
      style={{
        alignSelf: "flex-start",
        justifyContent: "center",
        marginLeft: -12, // Lines the arrow up with the page.
        minHeight: 48, // The same as page headers, so that it doesn't move between pages.
      }}
    >
      <IconButton icon="arrow-back" label="Back" onPress={onPress} />
    </View>
  );
}
