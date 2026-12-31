import type { ComponentProps } from "react";

import Text from "@/components/Text";
import { playback } from "@/player/playback";

/** What's below the title of the current episode, unless it couldn't be played. */
export default function PlayerSubtitle(props: ComponentProps<typeof Text>) {
  const failed = playback.use((state) => state.failed);
  if (!failed) return <Text {...props} />;
  return <Text {...props} accessibilityLiveRegion="polite" color="danger" role="alert">{"Couldn't play this episode"}</Text>;
}
