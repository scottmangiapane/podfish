import { useRouter, type Href } from "expo-router";
import type { ReactNode } from "react";
import { View } from "react-native";

import CoverRow from "@/components/CoverRow";
import Icon from "@/components/Icon";

interface TProps {
  coverPath: string;
  href: Href;
  imageUrl: string;
  label: string;
  mark?: ReactNode; // Goes before the subtitle.
  podcastTitle: string;
  subtitle: string;
  title: string;
}

/** Opens a podcast. */
export default function PodcastRow({ coverPath, href, imageUrl, label, mark, podcastTitle, subtitle, title }: TProps) {
  const router = useRouter();
  return (
    <CoverRow
      artworkUrl={imageUrl}
      coverPath={coverPath}
      label={label}
      mark={mark}
      onPress={() => router.push(href)}
      podcastTitle={podcastTitle}
      subtitle={subtitle}
      title={title}
    >
      <View style={{ alignItems: "center", width: 44 }}><Icon color="dim" name="chevron-right" /></View>
    </CoverRow>
  );
}
