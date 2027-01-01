import { Link, type Href } from "expo-router";
import { View } from "react-native";

import Cover from "@/components/Cover";
import PressLayer from "@/components/PressLayer";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { RADIUS } from "@/theme";

interface TProps {
  coverPath: string;
  href: Href;
  imageUrl: string;
  title: string;
  width: number;
}

export default function PodcastTile({ coverPath, href, imageUrl, title, width }: TProps) {
  return (
    <Link asChild href={href}>
      <Touchable accessibilityLabel={title} feedback="none" scrolls style={{ borderRadius: RADIUS.medium, gap: 8, width }}>
        {(state) => (
          <>
            <View>
              <Cover path={coverPath} size={width} title={title} url={imageUrl} />
              <PressLayer onCover radius={RADIUS.medium} state={state} />
            </View>
            <Text numberOfLines={1} size={14}>{title}</Text>
          </>
        )}
      </Touchable>
    </Link>
  );
}
