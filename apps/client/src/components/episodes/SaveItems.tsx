import { useEpisode } from "@/api/episodes";
import { useDeleteSavedEpisode, useSaveEpisode } from "@/api/saving";
import { SheetError, SheetItem } from "@/components/Sheet";
import type { TTrack } from "@/player/Player";
import { session } from "@/session";

const LABELS = {
  "": "Save on server",
  failed: "Try saving on server again",
  saved: "Save on server again",
};

interface TProps {
  onClose: () => void;
  onDelete: () => void;
  track: TTrack;
}

/** The part of an episode's menu for people who choose what's saved on the server. */
export default function SaveItems({ onClose, onDelete, track }: TProps) {
  const isAdmin = session.use((state) => state.user?.is_admin);
  const { data } = useEpisode(track.id); // The track may be from before it was saved.
  const save = useSaveEpisode();
  const cancel = useDeleteSavedEpisode();
  const state = data?.save_state ?? track.saveState ?? "";
  return (
    <>
      {state !== "waiting" && track.audioUrl !== "" && (
        <SheetItem icon="cloud-upload" label={LABELS[state]} onPress={() => save.mutate(track.id, { onSuccess: onClose })} />
      )}
      {isAdmin && state !== "" && (
        <SheetItem
          color={state === "saved" ? "danger" : undefined}
          icon={state === "saved" ? "delete-outline" : "close"}
          label={state === "saved" ? "Delete from server" : "Don't save on server"}
          onPress={() => state === "saved" ? onDelete() : cancel.mutate(track.id, { onSuccess: onClose })}
        />
      )}
      <SheetError error={save.error ?? cancel.error} />
    </>
  );
}
