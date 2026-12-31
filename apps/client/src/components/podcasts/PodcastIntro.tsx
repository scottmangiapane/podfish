import BackButton from "@/components/BackButton";
import CoverHeader from "@/components/CoverHeader";
import PodcastDescription from "@/components/podcasts/PodcastDescription";
import Text from "@/components/Text";
import { useIsWide } from "@/layout";

interface TProps {
  author: string;
  coverPath: string;
  description: string;
  imageUrl: string;
  onCollapse: () => void;
  title: string;
}

/** The top of a podcast's page, whether or not they're subscribed. */
export default function PodcastIntro({ author, coverPath, description, imageUrl, onCollapse, title }: TProps) {
  const isWide = useIsWide();
  return (
    <>
      <BackButton />
      <CoverHeader path={coverPath} title={title} url={imageUrl}>
        <Text numberOfLines={4} role="heading" size={isWide ? 40 : 24} weight="bold">{title}</Text>
        {author !== "" && <Text color="accent" numberOfLines={2} weight="semibold">{author}</Text>}
      </CoverHeader>
      <PodcastDescription html={description} onCollapse={onCollapse} />
    </>
  );
}
