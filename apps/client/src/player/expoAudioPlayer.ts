import { createAudioPlayer, setAudioModeAsync, type AudioStatus } from "expo-audio";
import { Platform } from "react-native";

import type { TSource } from "@/api/serverSource";
import { downloads } from "@/player/downloads";
import { headphones } from "@/player/headphones";
import { getLockScreenCover } from "@/player/lockScreenCover";
import { SKIP_BACK_SECONDS, SKIP_FORWARD_SECONDS, type TPlayer, type TPlayerStatus, type TTrack } from "@/player/Player";
import { audioSources } from "@/player/sources";

const END_SECONDS = 5; // How much to play if the audio has become too short to go back to the same place.

export function createExpoAudioPlayer(): TPlayer {
  const audio = createAudioPlayer(null, { updateInterval: 500 });
  const listeners = new Set<(status: TPlayerStatus) => void>();
  let current: TTrack | null = null;
  let isOnLockScreen = false;
  let isPaused = false;
  let isPending = false; // Seeking and rate changes only stick once the new source has loaded.
  let otherSources: TSource[] = []; // Tried if the current one can't be opened.
  let position = 0;
  let rate = 1;
  let startPosition = 0; // Where it was told to start, unless someone has moved it since.
  let volume = 1;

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

  function open(source: TSource) {
    audio.replace(source);
    applyVolume(); // Browsers go back to full volume for each episode.
  }

  function onStatus(status: AudioStatus) {
    // Browsers say it's loaded as soon as they try to play it, but they don't know its length yet.
    if (!status.error && status.isLoaded && status.duration > 0) otherSources = [];
    if (isPending && status.isLoaded) {
      isPending = false;
      applyRate();
      if (position > 0) void audio.seekTo(position);
      return; // This status still has the position from before the seek.
    }
    const failed = Boolean(status.error);
    const isAtEnd = status.duration > 0 && status.currentTime >= status.duration - 1;
    if (!isPending && !failed && isAtEnd && startPosition >= status.duration) {
      // This copy is shorter, probably because of its ads. Otherwise, it would skip to the next episode.
      seekTo(Math.max(0, status.duration - END_SECONDS));
      if (!isPaused) audio.play(); // Browsers pause at the end.
      return;
    }
    const nextSource = failed ? otherSources.shift() : undefined;
    if (nextSource) {
      isPending = true;
      open(nextSource);
      if (!isPaused) audio.play();
      return;
    }
    if (!isPending && !failed) position = status.currentTime;
    const next: TPlayerStatus = {
      position: isPending ? position : status.currentTime,
      duration: Number.isFinite(status.duration) ? status.duration : 0,
      playing: status.playing,
      loading: !failed && (isPending || status.isBuffering),
      finished: status.didJustFinish,
      failed,
    };
    if (!isPending || failed) listeners.forEach((listener) => listener(next));
  }
  audio.addListener("playbackStatusUpdate", onStatus);
  headphones?.useForSkipping(audio);

  function seekTo(seconds: number) {
    position = seconds;
    startPosition = 0;
    if (!isPending) void audio.seekTo(seconds);
  }

  function skip(seconds: number) {
    const target = (isPending ? position : audio.currentTime) + seconds;
    seekTo(Math.min(Math.max(target, 0), audio.duration || Infinity));
  }

  /** Headphones can only ask browsers for the next or previous track. */
  function skipWithHeadphones() {
    if (Platform.OS !== "web" || !navigator.mediaSession) return;
    navigator.mediaSession.setActionHandler("nexttrack", () => skip(SKIP_FORWARD_SECONDS));
    navigator.mediaSession.setActionHandler("previoustrack", () => skip(-SKIP_BACK_SECONDS));
  }

  /** Android stops background audio after a few minutes without this. */
  function showOnLockScreen(metadata: { artist: string; title: string }) {
    // Doing it again for the next episode would briefly make this a normal background app,
    // and Android doesn't let those go back to playing audio while the screen is off.
    if (isOnLockScreen) return audio.updateLockScreenMetadata(metadata);
    isOnLockScreen = true;
    audio.setActiveForLockScreen(true, metadata, {
      showSeekBackward: true,
      showSeekForward: true,
      seekBackwardIntervalSeconds: SKIP_BACK_SECONDS,
      seekForwardIntervalSeconds: SKIP_FORWARD_SECONDS,
    });
    skipWithHeadphones(); // The line above clears these.
  }

  return {
    load(track, startAt, newRate) {
      current = track;
      position = startAt;
      startPosition = startAt;
      isPending = true;
      rate = newRate;
      isPaused = true; // Until it's told to play.
      const downloaded = downloads.open(track.id);
      const sources = audioSources(track);
      if (downloaded) sources.unshift({ uri: downloaded });
      otherSources = sources.slice(1);
      open(sources[0]);
      const metadata = { title: track.title, artist: track.podcastTitle };
      showOnLockScreen(metadata);
      void getLockScreenCover(track).then((artworkUrl) => {
        if (artworkUrl && current === track) audio.updateLockScreenMetadata({ ...metadata, artworkUrl });
      });
    },
    unload() {
      current = null;
      otherSources = [];
      isPending = false;
      audio.pause();
      audio.clearLockScreenControls();
      isOnLockScreen = false;
      audio.replace(null);
      downloads.open(undefined);
    },
    play() {
      isPaused = false;
      audio.play();
    },
    pause() {
      isPaused = true;
      audio.pause();
    },
    seekTo,
    setRate(newRate) {
      rate = newRate;
      if (!isPending) applyRate();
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
