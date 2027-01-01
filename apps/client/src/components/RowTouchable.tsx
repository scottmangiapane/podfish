import type { ComponentProps } from "react";

import Touchable from "@/components/Touchable";
import { RADIUS } from "@/theme";

/** Goes behind what's in a row, so that all of it lights up, even under its buttons. Everything in the row that isn't a
 * button needs to let touches through. */
export default function RowTouchable(props: Omit<ComponentProps<typeof Touchable>, "scrolls" | "style">) {
  return (
    <Touchable
      {...props}
      scrolls
      style={{ borderRadius: RADIUS.medium, bottom: 4, left: -8, position: "absolute", right: -8, top: 4 }}
    />
  );
}
