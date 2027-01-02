import { useEpisode } from "@/api/episodes";
import { useDeleteSavedEpisode } from "@/api/saving";
import ConfirmSheet from "@/components/ConfirmSheet";
import type { TTrack } from "@/player/Player";

/** Asks before deleting an episode from the server, which may have the only copy. */
export default function DeleteSavedSheet({ onClose, track }: { onClose: () => void; track: TTrack }) {
  const { data } = useEpisode(track.id);
  const deleteSaved = useDeleteSavedEpisode();
  return (
    <ConfirmSheet
      error={deleteSaved.error}
      icon="delete-outline"
      label="Delete from server"
      message={data?.is_last_copy
        ? "This may be the last copy. The podcast doesn't have this episode anymore, so you might never get it back."
        : "If the podcast has removed this episode, you can't get it back."}
      onCancel={onClose}
      onConfirm={() => deleteSaved.mutate(track.id, { onSuccess: onClose })}
      title={`Delete ${track.title} from the server?`}
    />
  );
}
