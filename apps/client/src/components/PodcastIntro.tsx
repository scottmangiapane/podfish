import { useRouter, type Href } from "expo-router";

import BackButton from "@/components/BackButton";
import CoverHeader from "@/components/CoverHeader";
import PodcastDescription from "@/components/PodcastDescription";
import Text from "@/components/Text";
import { useIsWide } from "@/theme";

interface TProps {
  author: string;
  backTo: Href;
  coverPath: string;
  description: string;
  imageUrl: string;
  onCollapse: () => void;
  title: string;
}

/** The top of a podcast's page, whether or not they're subscribed. */
export default function PodcastIntro({ author, backTo, coverPath, description, imageUrl, onCollapse, title }: TProps) {
  const isWide = useIsWide();
  const router = useRouter();
  return (
    <>
      <BackButton onPress={() => router.dismissTo(backTo)} />
      <CoverHeader path={coverPath} title={title} url={imageUrl}>
        <Text numberOfLines={4} role="heading" size={isWide ? 32 : 24} weight="bold">{title}</Text>
        {author !== "" && <Text color="accent" numberOfLines={2} weight="semibold">{author}</Text>}
      </CoverHeader>
      <PodcastDescription html={description} onCollapse={onCollapse} />
    </>
  );
}
