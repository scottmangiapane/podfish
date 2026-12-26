import { Link } from "expo-router";
import { Pressable } from "react-native";

import type { TPodcast } from "@/api/types";
import Cover from "@/components/Cover";
import Text from "@/components/Text";

interface TProps {
  podcast: TPodcast;
  width: number;
}

export default function PodcastTile({ podcast, width }: TProps) {
  const title = podcast.title || podcast.rss;
  return (
    <Link asChild href={{ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }}>
      <Pressable accessibilityLabel={title} style={{ gap: 6, width }}>
        <Cover path={`/subscriptions/${podcast.podcast_id}/cover`} size={width} title={title} url={podcast.image_url} />
        <Text numberOfLines={1} size={13}>{title}</Text>
      </Pressable>
    </Link>
  );
}
