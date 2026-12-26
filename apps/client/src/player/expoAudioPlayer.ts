import { createAudioPlayer, setAudioModeAsync, type AudioStatus } from "expo-audio";
import { Platform } from "react-native";

import { downloads } from "@/player/downloads";
import { getLockScreenCover } from "@/player/lockScreenCover";
import { SKIP_BACK_SECONDS, SKIP_FORWARD_SECONDS, type TPlayer, type TPlayerStatus, type TTrack } from "@/player/Player";

export function createExpoAudioPlayer(): TPlayer {
  const audio = createAudioPlayer(null, { updateInterval: 500 });
  const listeners = new Set<(status: TPlayerStatus) => void>();
  // Seeking and rate changes only stick once the new source has loaded.
  let pending: { startAt: number } | null = null;
  let rate = 1;
  let volume = 1;
  let current: TTrack | null = null;

  setAudioModeAsync({
    playsInSilentMode: true,
    shouldPlayInBackground: true,
    interruptionMode: "doNotMix",
  }).catch((error) => console.warn("Could not configure background audio", error));

  function applyRate() {
    // Web only preserves pitch when asked for "high"; Android preserves it already,
    // and its native function rejects a second argument.
    if (Platform.OS === "web") audio.setPlaybackRate(rate, "high");
    else audio.setPlaybackRate(rate);
  }

  function applyVolume() {
    audio.volume = volume ** 2; // Ears notice small changes more when it's quiet, so this makes the slider feel even.
  }

  function onStatus(status: AudioStatus) {
    if (pending && status.isLoaded) {
      const { startAt } = pending;
      pending = null;
      applyRate();
      if (startAt > 0) void audio.seekTo(startAt);
      return; // This status still has the position from before the seek.
    }
    const failed = Boolean(status.error);
    const next: TPlayerStatus = {
      position: pending?.startAt ?? status.currentTime,
      duration: Number.isFinite(status.duration) ? status.duration : 0,
      playing: status.playing,
      loading: !failed && (pending !== null || status.isBuffering),
      finished: status.didJustFinish,
      failed,
    };
    if (!pending || failed) listeners.forEach((listener) => listener(next));
  }
  audio.addListener("playbackStatusUpdate", onStatus);

  return {
    load(track: TTrack, startAt, newRate) {
      current = track;
      pending = { startAt };
      rate = newRate;
      audio.replace({ uri: downloads.open(track.id) ?? track.audioUrl });
      applyVolume(); // Browsers go back to full volume for each episode.
      const metadata = { title: track.title, artist: track.podcastTitle };
      // Android stops background audio after a few minutes unless this is active.
      audio.setActiveForLockScreen(
        true,
        metadata,
        {
          showSeekBackward: true,
          showSeekForward: true,
          seekBackwardIntervalSeconds: SKIP_BACK_SECONDS,
          seekForwardIntervalSeconds: SKIP_FORWARD_SECONDS,
        },
      );
      void getLockScreenCover(track).then((artworkUrl) => {
        if (artworkUrl && current === track) audio.updateLockScreenMetadata({ ...metadata, artworkUrl });
      });
    },
    unload() {
      current = null;
      pending = null;
      audio.pause();
      audio.clearLockScreenControls();
      audio.replace(null);
      downloads.open(undefined);
    },
    play: () => audio.play(),
    pause: () => audio.pause(),
    seekTo(seconds) {
      if (pending) pending.startAt = seconds;
      else void audio.seekTo(seconds);
    },
    setRate(newRate) {
      rate = newRate;
      if (!pending) applyRate();
    },
    setVolume(newVolume) {
      volume = newVolume;
      applyVolume();
    },
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}
