import type { Href } from "expo-router";

import type { TIconName } from "@/components/Icon";

interface TSection {
  href: Href & string;
  icon: TIconName;
  label: string;
}

export const SECTIONS: TSection[] = [
  { href: "/", icon: "grid-view", label: "Podcasts" },
  { href: "/new", icon: "star-outline", label: "New" },
  { href: "/up-next", icon: "queue-music", label: "Up next" },
  { href: "/you", icon: "person-outline", label: "You" },
];

/** Podcast pages count as part of "/". */
export function currentSection(path: string) {
  return SECTIONS.find(({ href }) => href !== "/" && path.startsWith(href))?.href ?? "/";
}
