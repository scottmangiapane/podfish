import { View } from "react-native";

import IconButton from "@/components/IconButton";
import { useGoBack } from "@/hooks/useGoBack";

/** Does the same as the system's back gesture. */
export default function BackButton() {
  const goBack = useGoBack();
  return (
    <View
      style={{
        alignSelf: "flex-start",
        justifyContent: "center",
        marginLeft: -12, // Lines the arrow up with the page.
        minHeight: 48, // The same as page headers, so that it doesn't move between pages.
      }}
    >
      <IconButton icon="arrow-back" label="Back" onPress={goBack} />
    </View>
  );
}
