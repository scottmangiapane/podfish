import { Image } from "expo-image";
import { useState } from "react";
import { View } from "react-native";

import Text from "@/components/Text";
import { coverSource } from "@/coverSource";
import { session } from "@/session";
import { RADIUS, useColors } from "@/theme";

interface TProps {
  large?: boolean;
  path: string;
  raised?: boolean; // Adds a larger shadow.
  radius?: keyof typeof RADIUS;
  size: number;
  title: string;
  url: string;
}

export default function Cover({ large = false, path, raised = false, radius = "medium", size, title, url }: TProps) {
  const colors = useColors();
  session.use((state) => state); // The sources below depend on it.
  const [failed, setFailed] = useState<{ large: boolean; url: string } | null>(null);
  const failure = failed?.url === url ? failed : null;
  // Without a connection, sometimes only the small one is still in the cache.
  const showLarge = large && !failure;
  const showImage = url !== "" && (!failure || (large && failure.large));
  const small = coverSource(path, url, "small");
  return (
    <View
      style={{
        alignItems: "center",
        aspectRatio: 1,
        backgroundColor: colors.card,
        borderRadius: RADIUS[radius],
        boxShadow: raised ? `${colors.coverEdge}, 0 10px 28px rgba(0, 0, 0, 0.25)` : colors.coverEdge,
        justifyContent: "center",
        overflow: "hidden",
        width: size,
      }}
    >
      {showImage ? (
        <Image
          accessibilityLabel={`${title} cover`}
          key={size} // Otherwise, a blurry copy for the old size can replace the new one, such as when a phone is turned.
          onError={() => setFailed({ large: showLarge, url })}
          placeholder={showLarge ? small : undefined}
          placeholderContentFit="cover"
          recyclingKey={url}
          source={showLarge ? coverSource(path, url, "large") : small}
          style={{ height: "100%", width: "100%" }}
          transition={150}
        />
      ) : (
        <Text aria-hidden color="dim" size={20} weight="bold">{title.charAt(0).toUpperCase()}</Text>
      )}
    </View>
  );
}
