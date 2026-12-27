import { useNavigationContainerRef, useRouter, useSegments, type LinkProps } from "expo-router";
import { useState } from "react";

import { SECTIONS, type TSection } from "@/navigation";

type TPressEvent = Parameters<NonNullable<LinkProps["onPress"]>>[0];

export function useSections() {
  const navigation = useNavigationContainerRef();
  const router = useRouter();
  const segments: string[] = useSegments();
  const newest = SECTIONS.find(({ group }) => segments.includes(group));
  const [current, setCurrent] = useState(newest ?? SECTIONS[0]);
  if (newest && newest !== current) setCurrent(newest); // The full-screen player isn't in a section, so this stays.

  /** The section they're in goes to its main page. The others open where they left off. */
  function linkTo(section: TSection) {
    return {
      href: section.href,
      onPress: (event: TPressEvent) => {
        if (opensElsewhere(event)) return;
        event.preventDefault();
        if (section === current) router.dismissTo(section.href);
        else navigation.dispatch({ type: "JUMP_TO", payload: { name: section.group } });
      },
    };
  }

  return { current, linkTo };
}

/** Browsers open links in a new tab or window when these are held. */
function opensElsewhere(event: TPressEvent) {
  return "metaKey" in event && (event.metaKey || event.ctrlKey || event.shiftKey);
}
