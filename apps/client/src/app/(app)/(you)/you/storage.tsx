import { useState } from "react";
import { View } from "react-native";

import { useCheckFeed } from "@/api/podcasts";
import { useDeleteSavedPodcast, useRetrySaving, useSavePodcast, useSaving } from "@/api/saving";
import type { TSavedPodcast } from "@/api/types";
import ConfirmSheet from "@/components/ConfirmSheet";
import IconButton from "@/components/IconButton";
import LoadStatus from "@/components/LoadStatus";
import Message from "@/components/Message";
import Page from "@/components/Page";
import CheckFeedItem from "@/components/podcasts/CheckFeedItem";
import SaveModeItems from "@/components/podcasts/SaveModeItems";
import { SettingsRow, SettingsSection } from "@/components/Settings";
import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { formatBytes, formatCount } from "@/format";

const MODES = { all: "All episodes", new: "New episodes", off: "Not automatic" };

export default function Storage() {
  const query = useSaving();
  const savePodcast = useSavePodcast();
  const checkFeed = useCheckFeed();
  const retry = useRetrySaving();
  const deletePodcast = useDeleteSavedPodcast();
  const [chosen, setChosen] = useState<TSavedPodcast | null>(null);
  const [deleting, setDeleting] = useState<TSavedPodcast | null>(null);
  const { data } = query;
  const used = data?.podcasts.reduce((sum, { bytes }) => sum + bytes, 0) ?? 0;

  function choose(action: () => void) {
    setChosen(null);
    action();
  }

  return (
    <Page hasBack title="Storage">
      {data ? (
        <Text color="dim">
          {"Episodes saved on the server stay available if a podcast removes them. "}
          {data.podcasts.length > 0
            ? `They use ${formatBytes(used)}, and ${formatBytes(data.free)} is free.`
            : "To save some, open the options of a podcast or episode."}
        </Text>
      ) : <LoadStatus query={query} />}
      {data && data.problem !== "" && <Message error={new Error(data.problem)} />}
      <Message error={savePodcast.error ?? checkFeed.error ?? retry.error ?? deletePodcast.error} />
      {data && data.podcasts.length > 0 && (
        <SettingsSection title="Podcasts">
          {data.podcasts.map((podcast) => (
            <View key={podcast.podcast_id}>
              <SettingsRow detail={describe(podcast)} label={podcast.title}>
                <IconButton
                  color="dim"
                  icon="more-horiz"
                  label={`Options for ${podcast.title}`}
                  onPress={() => setChosen(podcast)}
                />
              </SettingsRow>
              {podcast.error !== "" && (
                <Text color="danger" size={14} style={{ paddingBottom: 12, paddingHorizontal: 16 }}>
                  {podcast.failed > 0
                    ? `${formatCount(podcast.failed, "episode")} couldn't be saved. ${podcast.error}`
                    : `${podcast.error} Trying again later.`}
                </Text>
              )}
            </View>
          ))}
        </SettingsSection>
      )}
      {chosen && (
        <Sheet onClose={() => setChosen(null)} title={chosen.title}>
          <SaveModeItems
            mode={chosen.save_mode}
            onChoose={(mode) => choose(() => savePodcast.mutate({ id: chosen.podcast_id, mode }))}
          />
          {chosen.error !== "" && (
            <SheetItem icon="replay" label="Try again now" onPress={() => choose(() => retry.mutate(chosen.podcast_id))} />
          )}
          {chosen.has_feed && (
            <CheckFeedItem
              checked={chosen.check_feed}
              onChange={(check) => choose(() => checkFeed.mutate({ check, id: chosen.podcast_id }))}
            />
          )}
          <SheetItem
            color="danger"
            icon="delete-outline"
            label={chosen.saved > 0 ? "Delete from server" : "Stop saving"}
            onPress={() => choose(() => setDeleting(chosen))}
          />
        </Sheet>
      )}
      {deleting && (
        <ConfirmSheet
          icon="delete-outline"
          label={deleting.saved > 0 ? "Delete" : "Stop saving"}
          message={warn(deleting)}
          onCancel={() => setDeleting(null)}
          onConfirm={() => {
            setDeleting(null);
            deletePodcast.mutate(deleting.podcast_id);
          }}
          title={deleting.saved > 0
            ? `Delete ${formatCount(deleting.saved, "saved episode")} of ${deleting.title}?`
            : `Stop saving ${deleting.title}?`}
        />
      )}
    </Page>
  );
}

function describe({ bytes, check_feed, followers, save_mode, saved, waiting }: TSavedPodcast) {
  return [
    MODES[save_mode],
    `${saved} saved`,
    waiting > 0 && `${waiting} waiting`,
    bytes > 0 && formatBytes(bytes),
    check_feed === false && "feed not checked",
    formatCount(followers, "follower"),
  ].filter(Boolean).join(", ");
}

function warn({ followers, removed }: TSavedPodcast) {
  return [
    followers > 0 && `${formatCount(followers, "person", "people")} ${followers === 1 ? "follows" : "follow"} this podcast.`,
    removed > 0 && `${formatCount(removed, "episode")} may not be available anywhere else, so you might never get ${removed === 1 ? "it" : "them"} back.`,
    "New episodes won't be saved anymore.",
  ].filter(Boolean).join(" ");
}
