import { SheetItem } from "@/components/Sheet";

interface TProps {
  checked: boolean;
  onChange: (check: boolean) => void;
}

/** For feeds that are gone, or that only say that a subscription has ended. */
export default function CheckFeedItem({ checked, onChange }: TProps) {
  return (
    <SheetItem
      icon={checked ? "sync-disabled" : "sync"}
      label={checked ? "Stop checking this feed" : "Check this feed again"}
      onPress={() => onChange(!checked)}
    />
  );
}
