import type { Href } from "expo-router";

import type { TIconName } from "@/components/Icon";

export interface TSection {
  group: string;
  href: Href & string;
  icon: TIconName;
  label: string;
}

/** Links to pages that every tab has open in the first group by alphabetical order, so that should stay "(home)". */
export const SECTIONS: TSection[] = [
  { group: "(home)", href: "/", icon: "grid-view", label: "Podcasts" },
  { group: "(new)", href: "/new", icon: "star-outline", label: "New" },
  { group: "(up-next)", href: "/up-next", icon: "queue-music", label: "Up next" },
  { group: "(you)", href: "/you", icon: "person-outline", label: "You" },
];
