import { View } from "react-native";

import IconButton from "@/components/IconButton";

export default function BackButton({ onPress }: { onPress: () => void }) {
  return (
    <View style={{ alignSelf: "flex-start", marginLeft: -12 }}>{/* Lines the arrow up with the page. */}
      <IconButton icon="arrow-back" label="Back" onPress={onPress} />
    </View>
  );
}
