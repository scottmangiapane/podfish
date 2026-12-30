import { Platform } from "react-native";

import { SKIP_BACK_SECONDS, SKIP_FORWARD_SECONDS } from "@/player/Player";
import { playback } from "@/player/playback";

const HOLD_MS = 250; // Keyboards repeat much faster, which would rush through the episode.

let isTabbing = false; // Whether someone is getting around with the Tab key instead of a mouse.
let lastSkip = 0;

/** On the website, the spacebar plays and pauses, and the left and right arrows skip. */
export function startShortcuts() {
  if (Platform.OS !== "web") return;
  // Capturing gets keys before the last button that was clicked, which would press itself again.
  window.addEventListener("keydown", onKeyDown, { capture: true });
  window.addEventListener("pointerdown", onPointerDown, { capture: true });
  return () => {
    window.removeEventListener("keydown", onKeyDown, { capture: true });
    window.removeEventListener("pointerdown", onPointerDown, { capture: true });
  };
}

function onPointerDown() {
  isTabbing = false;
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === "Tab") isTabbing = true;
  if (event.altKey || event.ctrlKey || event.metaKey || !playback.get().track) return;
  const element = event.target as Element;
  if (event.key === " " && !needsSpacebar(element)) {
    stop(event);
    if (!event.repeat) playback.toggle();
  }
  if ((event.key === "ArrowLeft" || event.key === "ArrowRight") && !event.shiftKey && !needsArrows(element)) {
    stop(event);
    if (event.repeat && Date.now() - lastSkip < HOLD_MS) return;
    lastSkip = Date.now();
    playback.skip(event.key === "ArrowLeft" ? -SKIP_BACK_SECONDS : SKIP_FORWARD_SECONDS);
  }
}

function stop(event: KeyboardEvent) {
  event.preventDefault(); // Otherwise, it scrolls the page.
  event.stopPropagation();
}

/** Text boxes do, and so do buttons that were reached with the Tab key. */
function needsSpacebar(element: Element) {
  return element.matches("input, textarea, select") || (isTabbing && element.matches("button, [role=button], [role=radio]"));
}

/** Our sliders don't use the keyboard, so skipping still works after clicking one. */
function needsArrows(element: Element) {
  return element.matches("input, textarea, select, [role=radio]")
    || document.querySelector("[aria-modal=true]") !== null
    || (isTabbing && scrollsSideways(element));
}

function scrollsSideways(element: Element | null): boolean {
  if (!element) return false;
  const canScroll = ["auto", "scroll"].includes(getComputedStyle(element).overflowX);
  return (canScroll && element.scrollWidth > element.clientWidth) || scrollsSideways(element.parentElement);
}
