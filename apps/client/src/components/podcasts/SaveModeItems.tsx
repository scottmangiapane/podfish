import type { TSaveMode } from "@/api/types";
import { SheetItem } from "@/components/Sheet";

interface TProps {
  mode: TSaveMode;
  onChoose: (mode: TSaveMode) => void;
}

/** Which of a podcast's episodes are saved on the server. */
export default function SaveModeItems({ mode, onChoose }: TProps) {
  return (
    <>
      <SheetItem icon="cloud-queue" label="Save new episodes on server" onPress={() => onChoose("new")} selected={mode === "new"} />
      <SheetItem icon="cloud-done" label="Save all episodes on server" onPress={() => onChoose("all")} selected={mode === "all"} />
      <SheetItem icon="cloud-off" label="Don't save automatically" onPress={() => onChoose("off")} selected={mode === "off"} />
    </>
  );
}
