import { useRouter } from "expo-router";
import { View } from "react-native";

import CoverRow from "@/components/CoverRow";
import Icon from "@/components/Icon";

interface TProps {
  id: string;
  imageUrl: string;
  label: string;
  podcastTitle: string;
  subtitle: string;
  title: string;
}

/** Opens a podcast. */
export default function PodcastRow({ id, imageUrl, label, podcastTitle, subtitle, title }: TProps) {
  const router = useRouter();
  return (
    <CoverRow
      artworkUrl={imageUrl}
      coverPath={`/subscriptions/${id}/cover`}
      label={label}
      onPress={() => router.push({ pathname: "/podcasts/[id]", params: { id } })}
      podcastTitle={podcastTitle}
      subtitle={subtitle}
      title={title}
    >
      <View style={{ alignItems: "center", width: 44 }}><Icon color="dim" name="chevron-right" /></View>
    </CoverRow>
  );
}
