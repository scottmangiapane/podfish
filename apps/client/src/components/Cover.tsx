import { Image } from "expo-image";
import { useState } from "react";
import { View, type DimensionValue } from "react-native";

import Text from "@/components/Text";
import { useColors } from "@/theme";

interface TProps {
  radius?: number;
  size?: DimensionValue;
  title: string;
  url: string;
}

export default function Cover({ radius = 10, size = "100%", title, url }: TProps) {
  const colors = useColors();
  const [failedURL, setFailedURL] = useState<string | null>(null);
  const showImage = url !== "" && url !== failedURL;
  return (
    <View
      style={{
        alignItems: "center",
        aspectRatio: 1,
        backgroundColor: colors.card,
        borderRadius: radius,
        justifyContent: "center",
        overflow: "hidden",
        width: size,
      }}
    >
      {showImage ? (
        <Image
          accessibilityLabel={`${title} cover`}
          onError={() => setFailedURL(url)}
          recyclingKey={url}
          source={url}
          style={{ height: "100%", width: "100%" }}
          transition={150}
        />
      ) : (
        <Text aria-hidden color="dim" size={20} weight="bold">{title.charAt(0).toUpperCase()}</Text>
      )}
    </View>
  );
}
