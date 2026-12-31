import { Link, type Href } from "expo-router";

import Cover from "@/components/Cover";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";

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
      <Touchable accessibilityLabel={title} style={{ gap: 8, width }}>
        <Cover path={coverPath} size={width} title={title} url={imageUrl} />
        <Text numberOfLines={1} size={14}>{title}</Text>
      </Touchable>
    </Link>
  );
}
