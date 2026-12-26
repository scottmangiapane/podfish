import type { TIconName } from "@/components/Icon";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";

interface TProps {
  icon: TIconName;
  label: string;
  message?: string;
  onCancel: () => void;
  onConfirm: () => void;
  title: string;
}

/** Asks before doing something that can't easily be undone. */
export default function ConfirmSheet({ icon, label, message, onCancel, onConfirm, title }: TProps) {
  return (
    <Sheet onClose={onCancel} title={title}>
      {message && <Text color="dim" style={{ paddingBottom: 8, paddingHorizontal: 20 }}>{message}</Text>}
      <SheetItem color="danger" icon={icon} label={label} onPress={onConfirm} />
      <SheetItem icon="close" label="Cancel" onPress={onCancel} />
    </Sheet>
  );
}
