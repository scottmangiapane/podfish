import { Link } from "expo-router";

import type { TPodcast } from "@/api/types";
import Cover from "@/components/Cover";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { podcastName } from "@/podcasts";

interface TProps {
  podcast: TPodcast;
  width: number;
}

export default function PodcastTile({ podcast, width }: TProps) {
  const title = podcastName(podcast);
  return (
    <Link asChild href={{ pathname: "/podcasts/[id]", params: { id: podcast.podcast_id } }}>
      <Touchable accessibilityLabel={title} style={{ gap: 8, width }}>
        <Cover path={`/subscriptions/${podcast.podcast_id}/cover`} size={width} title={title} url={podcast.image_url} />
        <Text numberOfLines={1} size={14}>{title}</Text>
      </Touchable>
    </Link>
  );
}
