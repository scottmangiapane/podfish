import { Link, type Href } from "expo-router";
import { useMemo } from "react";
import { View } from "react-native";

import Text from "@/components/Text";
import { parseHTML } from "@/html";
import { useColors } from "@/theme";

export default function ShowNotes({ html }: { html: string }) {
  const colors = useColors();
  const blocks = useMemo(() => parseHTML(html), [html]);
  if (blocks.length === 0) return <Text color="dim">{"This episode doesn't have show notes."}</Text>;
  return (
    <View style={{ gap: 12 }}>
      {blocks.map(({ bullet, depth, heading, spans }, index) => (
        <View key={index} style={{ flexDirection: "row", gap: 8, paddingLeft: depth * 20 }}>
          {bullet && <Text color="dim" size={16} style={{ minWidth: 16 }}>{bullet}</Text>}
          <Text
            role={heading ? "heading" : undefined}
            selectable
            size={heading ? 18 : 16}
            style={{ flex: 1, lineHeight: 25 }}
            weight={heading ? "bold" : "regular"}
          >
            {spans.map(({ bold, href, italic, text }, spanIndex) => {
              const style = { fontStyle: italic ? "italic" : "normal" } as const;
              const weight = heading ? "bold" : bold ? "semibold" : "regular";
              if (!href) return <Text key={spanIndex} size={heading ? 18 : 16} style={style} weight={weight}>{text}</Text>;
              return (
                <Link
                  href={href as Href}
                  key={spanIndex}
                  rel="noopener noreferrer nofollow"
                  style={[style, { color: colors.accent, textDecorationLine: "underline" }]}
                  target="_blank"
                >
                  {text}
                </Link>
              );
            })}
          </Text>
        </View>
      ))}
    </View>
  );
}
