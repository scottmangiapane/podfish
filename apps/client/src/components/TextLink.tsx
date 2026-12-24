import { Link, type Href } from "expo-router";

import { FONTS } from "@/components/Text";
import { useColors } from "@/theme";

interface TProps {
  href: Href;
  label: string;
}

export default function TextLink({ href, label }: TProps) {
  return (
    <Link
      href={href}
      style={{ color: useColors().accent, fontFamily: FONTS.semibold, fontSize: 15, paddingVertical: 12, textAlign: "center" }}
    >
      {label}
    </Link>
  );
}
