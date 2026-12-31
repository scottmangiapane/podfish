import type { TIconName } from "@/components/Icon";
import Sheet, { SheetError, SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";

interface TProps {
  error?: unknown; // For actions that keep it open until they're done.
  icon: TIconName;
  label: string;
  message?: string;
  onCancel: () => void;
  onConfirm: () => void;
  title: string;
}

/** Asks before doing something that can't easily be undone. */
export default function ConfirmSheet({ error, icon, label, message, onCancel, onConfirm, title }: TProps) {
  return (
    <Sheet onClose={onCancel} title={title}>
      {message && <Text color="dim" style={{ paddingBottom: 8, paddingHorizontal: 20 }}>{message}</Text>}
      <SheetError error={error} />
      <SheetItem color="danger" icon={icon} label={label} onPress={onConfirm} />
      <SheetItem icon="close" label="Cancel" onPress={onCancel} />
    </Sheet>
  );
}
