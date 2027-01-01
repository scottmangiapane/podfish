import { useState } from "react";
import { View } from "react-native";

import FormattedText, { LINE_HEIGHT } from "@/components/FormattedText";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { plainText } from "@/html";
import { RADIUS } from "@/theme";

const TEXT_STYLE = { lineHeight: LINE_HEIGHT };

interface TProps {
  html: string;
  onCollapse: () => void;
}

export default function PodcastDescription({ html, onCollapse }: TProps) {
  const [expanded, setExpanded] = useState(false);
  const [fullHeight, setFullHeight] = useState<number>();
  const [previewHeight, setPreviewHeight] = useState<number>();
  const text = plainText(html);
  if (text === "") return null;

  function toggle() {
    setExpanded(!expanded);
    if (expanded) onCollapse();
  }

  const measured = fullHeight !== undefined && previewHeight !== undefined;
  const isLong = measured && fullHeight > previewHeight + 1; // Heights can be off by a fraction.
  return (
    <View style={{ gap: 4, maxWidth: 720 }}>
      {/* An invisible copy, since only native can tell whether text was cut off. */}
      <View
        aria-hidden
        importantForAccessibility="no-hide-descendants"
        onLayout={(event) => setFullHeight(event.nativeEvent.layout.height)}
        pointerEvents="none"
        style={{ left: 0, opacity: 0, position: "absolute", right: 0, top: 0 }}
      >
        <Text style={TEXT_STYLE}>{text}</Text>
      </View>
      {measured && (expanded || !isLong) ? <FormattedText html={html} /> : (
        <View onLayout={(event) => setPreviewHeight(event.nativeEvent.layout.height)}>
          <Text numberOfLines={3} style={TEXT_STYLE}>{text}</Text>
        </View>
      )}
      {isLong && (
        <Touchable
          accessibilityRole="button"
          aria-expanded={expanded}
          onPress={toggle}
          style={{
            alignSelf: "flex-start",
            borderRadius: RADIUS.small,
            justifyContent: "center",
            marginHorizontal: -8, // Makes room for the highlight.
            minHeight: 44,
            paddingHorizontal: 8,
          }}
        >
          <Text color="accent" weight="semibold">{expanded ? "Show less" : "Show more"}</Text>
        </Touchable>
      )}
    </View>
  );
}
