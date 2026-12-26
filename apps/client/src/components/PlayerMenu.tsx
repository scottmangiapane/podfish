import { useRouter } from "expo-router";
import { useState } from "react";

import IconButton from "@/components/IconButton";
import Sheet, { SheetItem } from "@/components/Sheet";
import { playback, SLEEP_MINUTES } from "@/player/playback";

export default function PlayerMenu() {
  const track = playback.use((state) => state.track);
  const sleepAt = playback.use((state) => state.sleepAt);
  const router = useRouter();
  const [open, setOpen] = useState<"menu" | "sleep" | null>(null);

  function openNotes() {
    setOpen(null);
    if (track) router.dismissTo({ pathname: "/episodes/[id]", params: { id: track.id } });
  }

  function openPodcast() {
    setOpen(null);
    if (track) router.dismissTo({ pathname: "/podcasts/[id]", params: { id: track.podcastId } });
  }

  function setSleepTimer(timer: Parameters<typeof playback.setSleepTimer>[0]) {
    playback.setSleepTimer(timer);
    setOpen(null);
  }

  const stopTime = sleepAt === "end-of-episode" ? "after this episode"
    : sleepAt && `at ${new Date(sleepAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })}`;
  return (
    <>
      <IconButton icon="more-horiz" label="More options" onPress={() => setOpen("menu")} />
      {open === "menu" && (
        <Sheet onClose={() => setOpen(null)} title="Options">
          <SheetItem
            icon="bedtime"
            label={stopTime ? `Sleep timer, stops ${stopTime}` : "Sleep timer"}
            onPress={() => setOpen("sleep")}
          />
          <SheetItem icon="notes" label="Show notes" onPress={openNotes} />
          <SheetItem icon="podcasts" label="Go to podcast" onPress={openPodcast} />
        </Sheet>
      )}
      {open === "sleep" && (
        <Sheet onClose={() => setOpen(null)} title="Sleep timer">
          {SLEEP_MINUTES.map((minutes) => (
            <SheetItem key={minutes} label={`${minutes} minutes`} onPress={() => setSleepTimer(minutes)} />
          ))}
          <SheetItem label="End of episode" onPress={() => setSleepTimer("end-of-episode")} selected={sleepAt === "end-of-episode"} />
          {sleepAt !== null && <SheetItem color="danger" label="Turn off" onPress={() => setSleepTimer(null)} />}
        </Sheet>
      )}
    </>
  );
}
