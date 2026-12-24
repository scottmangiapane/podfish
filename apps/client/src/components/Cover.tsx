import { Image } from "expo-image";
import { useState } from "react";
import { View, type DimensionValue } from "react-native";

import Text from "@/components/Text";
import { session } from "@/session";
import { useColors } from "@/theme";

interface TProps {
  /** Shows the original, which can be several megabytes. */
  full?: boolean;
  path: string; // of the small copy on our server
  radius?: number;
  size?: DimensionValue;
  title: string;
  url: string;
}

export default function Cover({ full = false, path, radius = 10, size = "100%", title, url }: TProps) {
  const colors = useColors();
  const serverURL = session.use((state) => state.serverURL);
  const token = session.use((state) => state.token);
  const [failed, setFailed] = useState({ count: 0, url });
  const small = {
    cacheKey: `small:${url}`, // Changes along with the cover, unlike the path.
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    uri: `${serverURL}/api/v1${path}`,
  };
  const original = { uri: url };
  // Each one is a fallback for the one before it.
  const sources = full ? [original, small] : [small, original];
  const failures = failed.url === url ? failed.count : 0;
  const source = url === "" ? undefined : sources[failures];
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
      {source ? (
        <Image
          accessibilityLabel={`${title} cover`}
          onError={() => setFailed({ count: failures + 1, url })}
          placeholder={full && failures === 0 ? small : undefined}
          placeholderContentFit="cover"
          recyclingKey={url}
          source={source}
          style={{ height: "100%", width: "100%" }}
          transition={150}
        />
      ) : (
        <Text aria-hidden color="dim" size={20} weight="bold">{title.charAt(0).toUpperCase()}</Text>
      )}
    </View>
  );
}
