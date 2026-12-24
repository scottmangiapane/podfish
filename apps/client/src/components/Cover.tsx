import { Image } from "expo-image";
import { useState } from "react";
import { View, type DimensionValue } from "react-native";

import Text from "@/components/Text";
import { session } from "@/session";
import { useColors } from "@/theme";

interface TProps {
  large?: boolean;
  path: string; // of the copy on our server
  radius?: number;
  size?: DimensionValue;
  title: string;
  url: string; // of the original, which only tells us when the cover changes
}

export default function Cover({ large = false, path, radius = 10, size = "100%", title, url }: TProps) {
  const colors = useColors();
  const { serverURL, token } = session.use((state) => state);
  const [failedURL, setFailedURL] = useState<string | null>(null);
  const showImage = url !== "" && url !== failedURL;
  const small = {
    cacheKey: `small:${url}`,
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    uri: `${serverURL}/api/v1${path}`,
  };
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
          placeholder={large ? small : undefined}
          placeholderContentFit="cover"
          recyclingKey={url}
          source={large ? { ...small, cacheKey: `large:${url}`, uri: `${small.uri}?size=large` } : small}
          style={{ height: "100%", width: "100%" }}
          transition={150}
        />
      ) : (
        <Text aria-hidden color="dim" size={20} weight="bold">{title.charAt(0).toUpperCase()}</Text>
      )}
    </View>
  );
}
