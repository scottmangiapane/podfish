import { useEffect } from "react";
import { Platform } from "react-native";

import { playback } from "@/player/playback";

let isTabbing = false; // Whether someone is getting around with the Tab key instead of a mouse.

/** Plays and pauses with the spacebar on the website. */
export function useSpacebar() {
  useEffect(() => {
    if (Platform.OS !== "web") return;
    // Capturing gets it before the last button that was clicked, which would press itself again.
    window.addEventListener("keydown", onKeyDown, { capture: true });
    window.addEventListener("pointerdown", onPointerDown, { capture: true });
    return () => {
      window.removeEventListener("keydown", onKeyDown, { capture: true });
      window.removeEventListener("pointerdown", onPointerDown, { capture: true });
    };
  }, []);
}

function onPointerDown() {
  isTabbing = false;
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === "Tab") isTabbing = true;
  if (event.key !== " " || event.altKey || event.ctrlKey || event.metaKey) return;
  if (!playback.get().track || needsSpacebar(event.target as Element)) return;
  event.preventDefault(); // Otherwise, it scrolls the page.
  event.stopPropagation();
  if (!event.repeat) playback.toggle();
}

/** Text boxes do, and so do buttons that were reached with the Tab key. */
function needsSpacebar(element: Element) {
  return element.matches("input, textarea, select") || (isTabbing && element.matches("button, [role=button], [role=radio]"));
}
