import { Link, type Href } from "expo-router";

import { FONTS } from "@/components/Text";
import { useColors } from "@/theme";

interface TProps {
  href: Href;
  label: string;
  replace?: boolean; // Instead of being able to go back to this page.
}

export default function TextLink({ href, label, replace }: TProps) {
  return (
    <Link
      href={href}
      replace={replace}
      style={{ color: useColors().accent, fontFamily: FONTS.semibold, fontSize: 16, paddingVertical: 12, textAlign: "center" }}
    >
      {label}
    </Link>
  );
}
