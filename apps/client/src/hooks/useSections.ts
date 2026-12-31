import { useNavigationContainerRef, useRouter, useSegments, type LinkProps } from "expo-router";
import { useState } from "react";

import { scrollToTop } from "@/hooks/useScrollToTop";
import { useNavigation } from "@/layout";
import { SECTIONS, type TSection } from "@/navigation";

type TPressEvent = Parameters<NonNullable<LinkProps["onPress"]>>[0];

export function useSections() {
  const keepsPlace = useNavigation() !== "sidebar"; // Phone apps do this for tabs, but links on websites don't.
  const navigation = useNavigationContainerRef();
  const router = useRouter();
  const segments: string[] = useSegments();
  const newest = SECTIONS.find(({ group }) => segments.includes(group));
  const [current, setCurrent] = useState(newest ?? SECTIONS[0]);
  if (newest && newest !== current) setCurrent(newest); // The full-screen player isn't in a section, so this stays.

  /** Goes to the main page of a section, or to the top if it's already there. Tabs open where they left off instead. */
  function linkTo(section: TSection) {
    return {
      href: section.href,
      onPress: (event: TPressEvent) => {
        if (opensElsewhere(event)) return;
        event.preventDefault();
        const isCurrent = section === current;
        if (!isCurrent && keepsPlace) navigation.dispatch({ type: "JUMP_TO", payload: { name: section.group } });
        else if (!isCurrent || !scrollToTop()) router.dismissTo(section.href);
      },
    };
  }

  return { current, linkTo };
}

/** Browsers open links in a new tab or window when these are held. */
function opensElsewhere(event: TPressEvent) {
  return "metaKey" in event && (event.metaKey || event.ctrlKey || event.shiftKey);
}
