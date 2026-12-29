/* eslint-disable @typescript-eslint/no-require-imports -- Imports can't load the app a second time. */
import type { AudioStatus } from "expo-audio";

import type { TEpisodeDetails } from "@/api/types";
import type { TNativeDownload } from "@/player/downloader";
import type { TTrack } from "@/player/Player";

type TReply = (body: any) => unknown;

/** The server is out of reach until a test adds replies. */
export const server = {
  replies: {} as Record<string, TReply>,
  requests: [] as { body: any; path: string }[],
};

globalThis.fetch = jest.fn(async (url: RequestInfo | URL, options?: RequestInit) => {
  await null; // Real replies never arrive right away.
  const path = String(url).split("/api/v1")[1];
  const reply = server.replies[path];
  if (!reply) throw new TypeError("Network request failed");
  const body = options?.body ? JSON.parse(String(options.body)) : undefined;
  server.requests.push({ body, path });
  const text = JSON.stringify(await reply(body));
  return { ok: true, status: 200, text: async () => text } as Response;
});

export function resetDevice() {
  localStorage.clear();
  server.replies = {};
  server.requests = [];
}

/** Opens the app from scratch. Calling it again is like restarting it, since storage is kept. */
export function openApp(username = "tester") {
  localStorage.setItem("session.user", JSON.stringify({ user_id: username, username }));
  jest.resetModules();
  const { autoplay } = require("@/player/autoplay") as typeof import("@/player/autoplay");
  const { createAudioPlayer } = require("expo-audio") as typeof import("expo-audio");
  const { downloader } = require("@/player/downloader") as typeof import("@/player/downloader");
  const { downloads } = require("@/player/downloads") as typeof import("@/player/downloads");
  const { playback } = require("@/player/playback") as typeof import("@/player/playback");
  const { progress } = require("@/player/progress") as typeof import("@/player/progress");
  const { queue } = require("@/player/queue") as typeof import("@/player/queue");
  const { session } = require("@/session") as typeof import("@/session");
  const audio = jest.mocked(createAudioPlayer(null));
  const files = jest.mocked(downloader!);

  /** Reports what the audio player is doing. */
  function report(status: Partial<AudioStatus>) {
    const listener = audio.addListener.mock.calls[0][1] as (status: AudioStatus) => void;
    listener({
      currentTime: 0,
      didJustFinish: false,
      duration: 0,
      error: null,
      isBuffering: false,
      isLoaded: true,
      playing: false,
      ...status,
    } as AudioStatus);
  }

  return {
    audio,
    downloads,
    files,
    playback,
    progress,
    queue,
    report,
    session,
    setAutoplay: autoplay.setEnabled,

    /** Plays an episode and lets it load. */
    play(track: TTrack) {
      playback.playTrack(track);
      report({});
      report({ currentTime: progress.get(track.id).position, duration: track.duration, playing: true });
    },

    lastSource: () => audio.replace.mock.lastCall?.[0],

    /** Sets what Android says about the downloads, and lets the app notice. */
    async setFiles(items: TNativeDownload[]) {
      files.getAll.mockResolvedValue(items);
      files.getUri.mockImplementation((id) =>
        items.some((item) => item.id === id && item.state === "done") ? `file:///${id}` : null);
      await downloads.refresh();
    },
  };
}

export type TApp = ReturnType<typeof openApp>;

export function makeEpisode(id: string): TEpisodeDetails {
  return {
    audio_url: `https://example.com/${id}.mp3`,
    description: `<p>Notes for ${id}</p>`,
    duration: 600,
    episode_id: id,
    image_url: "",
    in_feed: true,
    podcast_id: "podcast",
    podcast_image_url: "",
    podcast_title: "Podcast",
    published_at: "2026-01-01T00:00:00Z",
    save_state: "",
    title: `Episode ${id}`,
  };
}

export function makeTrack(id: string): TTrack {
  return {
    artworkUrl: "",
    audioUrl: `https://example.com/${id}.mp3`,
    duration: 600,
    id,
    podcastId: "podcast",
    podcastTitle: "Podcast",
    title: `Episode ${id}`,
  };
}
