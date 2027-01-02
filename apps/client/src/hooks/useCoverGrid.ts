import { useState } from "react";
import type { LayoutChangeEvent } from "react-native";

import { useIsWide, useNavigation, usePagePadding } from "@/layout";

/** Fits as many covers in each row as there's space for. The width is 0 until it's measured. */
export function useCoverGrid() {
  const isWide = useIsWide();
  const minWidth = useNavigation() === "side-tabs" ? 110 : 130; // About as small as on an upright phone.
  const padding = usePagePadding();
  const [width, setWidth] = useState(0);

  const gap = isWide ? 20 : 12;
  const columns = Math.max(3, Math.floor((width - 2 * padding + gap) / (minWidth + gap)));
  const tileWidth = width && Math.floor((width - 2 * padding - gap * (columns - 1)) / columns);

  function measure(event: LayoutChangeEvent) {
    setWidth(event.nativeEvent.layout.width);
  }

  return { columns, gap, measure, tileWidth };
}
