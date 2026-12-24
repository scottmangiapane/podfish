import { useRouter } from "expo-router";
import { useState } from "react";

import IconButton from "@/components/IconButton";
import Sheet, { SheetItem } from "@/components/Sheet";
import { playback, SLEEP_MINUTES } from "@/player/playback";

export default function PlayerMenu() {
  const podcastId = playback.use((state) => state.track?.podcastId);
  const sleepAt = playback.use((state) => state.sleepAt);
  const router = useRouter();
  const [open, setOpen] = useState<"menu" | "sleep" | null>(null);

  function openPodcast() {
    setOpen(null);
    if (podcastId) router.dismissTo({ pathname: "/podcasts/[id]", params: { id: podcastId } });
  }

  function setSleepTimer(minutes: number | null) {
    playback.setSleepTimer(minutes);
    setOpen(null);
  }

  const stopTime = sleepAt && new Date(sleepAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
  return (
    <>
      <IconButton icon="more-horiz" label="More options" onPress={() => setOpen("menu")} />
      {open === "menu" && (
        <Sheet onClose={() => setOpen(null)} title="Options">
          <SheetItem
            icon="bedtime"
            label={stopTime ? `Sleep timer, stops at ${stopTime}` : "Sleep timer"}
            onPress={() => setOpen("sleep")}
          />
          <SheetItem icon="podcasts" label="Go to podcast" onPress={openPodcast} />
        </Sheet>
      )}
      {open === "sleep" && (
        <Sheet onClose={() => setOpen(null)} title="Stop playing after">
          {SLEEP_MINUTES.map((minutes) => (
            <SheetItem key={minutes} label={`${minutes} minutes`} onPress={() => setSleepTimer(minutes)} />
          ))}
          {sleepAt !== null && <SheetItem color="danger" label="Turn off" onPress={() => setSleepTimer(null)} />}
        </Sheet>
      )}
    </>
  );
}
