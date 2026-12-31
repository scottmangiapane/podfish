import { makeTrack, openApp, resetDevice, server, type TApp } from "@/testing/app";

const a = makeTrack("a");
const b = makeTrack("b");
let app: TApp;

beforeEach(() => {
  resetDevice();
  app = openApp();
});

afterEach(() => jest.useRealTimers());

test("starts where you left off, once the audio has loaded", () => {
  app.progress.save("a", 90);
  app.playback.playTrack(a);
  expect(app.lastSource()).toEqual({ uri: a.audioUrl });
  expect(app.audio.seekTo).not.toHaveBeenCalled();
  app.report({});
  expect(app.audio.seekTo).toHaveBeenCalledWith(90);
});

test("remembers the episode and position after a restart", async () => {
  app.play(a);
  app.report({ currentTime: 42, playing: true });
  app.report({ currentTime: 42, playing: false });
  app = openApp();
  expect(app.playback.get()).toMatchObject({ playing: false, position: 42, track: a });
  app.playback.toggle();
  app.report({});
  expect(app.audio.seekTo).toHaveBeenCalledWith(42);
});

test("saves the position while playing", () => {
  jest.useFakeTimers();
  app.play(a);
  app.report({ currentTime: 3, playing: true });
  expect(app.progress.get("a").position).toBe(0);
  jest.advanceTimersByTime(6000);
  app.report({ currentTime: 9, playing: true });
  expect(app.progress.get("a").position).toBe(9);
});

test("remembers how long the audio really is, instead of what the feed says", () => {
  app.play(a);
  app.report({ currentTime: 610, duration: 660.4, playing: true });
  app.report({ currentTime: 610, duration: 660.4, playing: false });
  expect(app.progress.get("a")).toEqual({ duration: 660, played: false, position: 610 });
  app = openApp();
  expect(app.playback.get()).toMatchObject({ duration: 660, position: 610 });
  app.playback.skip(-10);
  expect(app.progress.get("a")).toEqual({ duration: 660, played: false, position: 600 });
});

test("starts near the end if the audio is shorter than last time, instead of skipping the rest", () => {
  app.progress.save("a", 590, false, { duration: 600 });
  app.playback.playTrack(a);
  app.report({ duration: 580 });
  app.audio.play.mockClear();
  app.report({ currentTime: 580, didJustFinish: true, duration: 580 });
  expect(app.audio.seekTo).toHaveBeenLastCalledWith(575);
  expect(app.audio.play).toHaveBeenCalled();
  expect(app.progress.get("a").played).toBe(false);
  app.report({ currentTime: 580, didJustFinish: true, duration: 580 });
  expect(app.progress.get("a").played).toBe(true);
});

test("skipping stays within the episode", () => {
  app.play(a);
  app.report({ currentTime: 5, duration: 600, playing: true });
  app.playback.skip(-10);
  expect(app.audio.seekTo).toHaveBeenLastCalledWith(0);
  app.playback.seekTo(590);
  app.playback.skip(30);
  expect(app.audio.seekTo).toHaveBeenLastCalledWith(600);
});

test("keeps the volume for the next episode and after a restart", () => {
  app.playback.setVolume(0.5);
  app.audio.volume = 1; // Browsers do this when the episode changes.
  app.play(a);
  expect(app.audio.volume).toBe(0.25);
  app = openApp();
  app.play(b);
  expect(app.playback.get().volume).toBe(0.5);
  expect(app.audio.volume).toBe(0.25);
});

test("unmuting goes back to the same volume", () => {
  app.playback.setVolume(0.5);
  app.playback.setMuted(true);
  expect(app.audio.volume).toBe(0);
  app.playback.setMuted(false);
  expect(app.audio.volume).toBe(0.25);
});

describe("losing the connection", () => {
  beforeEach(() => {
    app.play(a);
    app.report({ currentTime: 120, playing: true });
    app.report({ currentTime: 120, error: "Source error", isLoaded: false });
    app.audio.replace.mockClear();
    app.audio.seekTo.mockClear();
  });

  test("play loads the episode again, from the same place", () => {
    expect(app.playback.get()).toMatchObject({ loading: false, playing: false, position: 120 });
    app.playback.toggle();
    expect(app.lastSource()).toEqual({ uri: a.audioUrl });
    app.report({});
    expect(app.audio.seekTo).toHaveBeenCalledWith(120);
  });

  test("the episode's own play button does too", () => {
    app.playback.playTrack(a);
    expect(app.audio.replace).toHaveBeenCalledTimes(1);
  });

  test("trying again too early doesn't lose your place", () => {
    app.playback.toggle();
    app.report({ error: "Source error", isLoaded: false }); // The publisher's copy
    app.report({ error: "Source error", isLoaded: false }); // The server's copy
    app.report({ isLoaded: false }); // The player goes on reporting that it's at the start.
    expect(app.playback.get()).toMatchObject({ loading: false, position: 120 });
    app.playback.toggle();
    app.report({});
    expect(app.audio.seekTo).toHaveBeenCalledWith(120);
  });

  test("uses the downloaded copy if there is one by now", async () => {
    app.downloads.start(a);
    await app.setFiles([{ id: "a", received: 9, state: "done", total: 9 }]);
    app.playback.toggle();
    expect(app.lastSource()).toEqual({ uri: "file:///a" });
  });

  test("the lock screen can start it again by itself", () => {
    app.report({ currentTime: 120, playing: true });
    app.playback.toggle();
    expect(app.audio.pause).toHaveBeenCalled();
    expect(app.audio.replace).not.toHaveBeenCalled();
  });
});

describe("finishing an episode", () => {
  test("marks it as played and starts the next in the queue", () => {
    app.queue.playLast(b);
    app.play(a);
    app.report({ currentTime: 600, didJustFinish: true });
    expect(app.progress.get("a")).toEqual({ duration: 600, played: true, position: 0 });
    expect(app.playback.get().track).toEqual(b);
    expect(app.lastSource()).toEqual({ uri: b.audioUrl });
    expect(app.queue.next()).toBeUndefined();
  });

  test("keeps the same lock screen controls, so that Android lets it continue while the screen is off", () => {
    app.queue.playLast(b);
    app.play(a);
    app.report({ currentTime: 600, didJustFinish: true });
    expect(app.audio.setActiveForLockScreen).toHaveBeenCalledTimes(1);
    expect(app.audio.clearLockScreenControls).not.toHaveBeenCalled();
    expect(app.audio.updateLockScreenMetadata).toHaveBeenLastCalledWith({ artist: b.podcastTitle, title: b.title });
    app.playback.unload();
    app.play(a);
    expect(app.audio.setActiveForLockScreen).toHaveBeenCalledTimes(2);
  });

  test("closes the player when the queue is empty", () => {
    app.play(a);
    app.report({ currentTime: 600, didJustFinish: true });
    expect(app.playback.get()).toMatchObject({ playing: false, position: 0, track: null });
    expect(app.audio.clearLockScreenControls).toHaveBeenCalled();
    app = openApp();
    expect(app.playback.get().track).toBeNull();
  });
});

describe("stopping during the credits", () => {
  const stopAt = (currentTime: number) => {
    app.play(a);
    app.report({ currentTime, duration: 600, playing: true });
    app.report({ currentTime, duration: 600 });
  };

  test("doesn't count as finished yet, since they may come back", () => {
    stopAt(580);
    app.playback.toggle();
    expect(app.progress.get("a")).toMatchObject({ played: false, position: 580 });
  });

  test("counts once they play something else", () => {
    stopAt(580);
    app.playback.playTrack(b);
    expect(app.progress.get("a")).toMatchObject({ played: true, position: 0 });
    expect(app.playback.get().track).toEqual(b);
  });

  test("counts even if the app restarted in between", () => {
    stopAt(580);
    app = openApp();
    app.playback.playTrack(b);
    expect(app.progress.get("a").played).toBe(true);
  });

  test("doesn't count any earlier", () => {
    stopAt(560);
    app.playback.playTrack(b);
    expect(app.progress.get("a")).toMatchObject({ played: false, position: 560 });
  });

  test("doesn't go by the feed's length", () => {
    app.progress.save("a", 580);
    app = openApp();
    localStorage.setItem("playback.track", JSON.stringify(a));
    app = openApp();
    app.playback.playTrack(b);
    expect(app.progress.get("a")).toMatchObject({ played: false, position: 580 });
  });

  test("leaves more of a short episode", () => {
    app.play(a);
    app.report({ currentTime: 40, duration: 60, playing: true });
    app.playback.playTrack(b);
    expect(app.progress.get("a")).toMatchObject({ played: false, position: 40 });
  });
});

describe("the listening history", () => {
  const sent = async () => {
    server.replies["/progress/sync"] = () => ({ changes: [], version: 1 });
    await app.progress.sync();
    return server.requests.flatMap(({ body }) => body.changes);
  };

  beforeEach(() => {
    jest.useFakeTimers();
    app.play(a);
  });

  test("leaves out something that was only played for a moment", async () => {
    jest.advanceTimersByTime(20_000);
    app.report({ currentTime: 20, playing: true });
    app.report({ currentTime: 20 });
    jest.advanceTimersByTime(60_000); // Being paused doesn't count.
    app.playback.seekTo(300);
    const changes = await sent();
    expect(changes.at(-1)).toMatchObject({ position: 300 });
    expect(changes.filter(({ listened_age_ms }) => listened_age_ms !== undefined)).toEqual([]);
  });

  test("has when it was last playing, even if it's marked as played later", async () => {
    jest.advanceTimersByTime(40_000);
    app.report({ currentTime: 40, playing: false });
    jest.advanceTimersByTime(60_000);
    app.playback.setPlayed("a", true);
    app.playback.setPlayed("a", false);
    jest.advanceTimersByTime(1000);
    expect((await sent()).at(-1)).toMatchObject({ age_ms: 1000, listened_age_ms: 61_000, played: false });
  });

  test("starts over with the next episode", async () => {
    jest.advanceTimersByTime(40_000);
    app.queue.playLast(b);
    app.report({ currentTime: 600, didJustFinish: true });
    app.report({ currentTime: 5, playing: true });
    app.report({ currentTime: 5 });
    const changes = await sent();
    expect(changes.find(({ episode_id }) => episode_id === "a").listened_age_ms).toBe(0);
    expect(changes.find(({ episode_id }) => episode_id === "b").listened_age_ms).toBeUndefined();
  });
});

describe("the sleep timer", () => {
  beforeEach(() => {
    jest.useFakeTimers();
    app.queue.playLast(b);
    app.play(a);
    app.playback.setSleepTimer(15);
  });

  test("pauses when it runs out", () => {
    jest.advanceTimersByTime(14 * 60_000);
    app.report({ currentTime: 1, playing: true });
    expect(app.audio.pause).not.toHaveBeenCalled();
    jest.advanceTimersByTime(60_000);
    app.report({ currentTime: 2, playing: true });
    expect(app.audio.pause).toHaveBeenCalledTimes(1);
    expect(app.playback.get().sleepAt).toBeNull();
  });

  test("gets the next episode ready without starting it", () => {
    app.progress.save("b", 90);
    app.audio.play.mockClear();
    jest.advanceTimersByTime(15 * 60_000);
    app.report({ currentTime: 600, didJustFinish: true });
    expect(app.playback.get()).toMatchObject({ playing: false, position: 90, sleepAt: null, track: b });
    expect(app.queue.next()).toBeUndefined();
    expect(app.audio.play).not.toHaveBeenCalled();
    app.playback.toggle();
    app.report({});
    expect(app.lastSource()).toEqual({ uri: b.audioUrl });
    expect(app.audio.seekTo).toHaveBeenLastCalledWith(90);
  });

  test("can stop at the end of the episode, however long that takes", () => {
    app.playback.setSleepTimer("end-of-episode");
    jest.advanceTimersByTime(90 * 60_000);
    app.report({ currentTime: 599, playing: true });
    expect(app.audio.pause).not.toHaveBeenCalled();
    app.report({ currentTime: 600, didJustFinish: true });
    expect(app.progress.get("a").played).toBe(true);
    expect(app.playback.get()).toMatchObject({ playing: false, sleepAt: null, track: b });
  });
});

test("marking the playing episode as played moves on", () => {
  app.queue.playLast(b);
  app.play(a);
  app.playback.setPlayed("a", true);
  expect(app.progress.get("a").played).toBe(true);
  expect(app.playback.get().track).toEqual(b);
});

test("marking a paused episode as played moves on without playing", () => {
  app.queue.playLast(b);
  app.play(a);
  app.report({ currentTime: 5, playing: true });
  app.report({ currentTime: 5, playing: false });
  app.audio.play.mockClear();
  app.playback.setPlayed("a", true);
  expect(app.progress.get("a").played).toBe(true);
  expect(app.playback.get()).toMatchObject({ playing: false, track: b });
  expect(app.audio.play).not.toHaveBeenCalled();
});

describe("saved copies", () => {
  const SAVED_COPY = { headers: { Authorization: "Bearer token" }, uri: "/api/v1/episodes/a/audio" };
  const saved = { ...a, saveState: "saved" as const };

  test("play first, and the publisher's takes over if there's a problem", () => {
    app.progress.save("a", 90);
    app.playback.playTrack(saved);
    expect(app.lastSource()).toEqual(SAVED_COPY);
    app.report({ playing: true }); // Browsers say this before they've loaded anything.
    app.audio.play.mockClear();
    app.report({ error: "Source error", isLoaded: false });
    expect(app.lastSource()).toEqual({ uri: a.audioUrl }); // Without our token.
    expect(app.audio.play).toHaveBeenCalled();
    app.report({});
    expect(app.audio.seekTo).toHaveBeenCalledWith(90);
  });

  test("are a last resort if we didn't know about them", () => {
    app.playback.playTrack(a);
    expect(app.lastSource()).toEqual({ uri: a.audioUrl });
    app.report({ error: "Source error", isLoaded: false });
    expect(app.lastSource()).toEqual(SAVED_COPY);
  });

  test("don't start after playback was stopped", () => {
    app.playback.playTrack(saved);
    app.report({ playing: true });
    app.playback.toggle();
    app.playback.playTrack({ ...b, saveState: "saved" });
    app.audio.play.mockClear();
    app.report({ isLoaded: false });
    app.playback.unload();
    app.report({ error: "Source error", isLoaded: false });
    expect(app.audio.play).not.toHaveBeenCalled();
  });

  test("don't replace an episode that already started", () => {
    app.play(saved);
    app.report({ currentTime: 5, duration: 600, playing: true });
    const sources = app.audio.replace.mock.calls.length;
    app.report({ error: "Source error", isLoaded: false });
    expect(app.audio.replace).toHaveBeenCalledTimes(sources);
  });
});

test("says when an episode can't be played, until it's tried again", () => {
  app.playback.playTrack(a);
  const error = { message: "Not found" } as never;
  app.report({ error, isLoaded: false }); // It tries our server next.
  expect(app.playback.get().failed).toBe(false);
  app.report({ error, isLoaded: false });
  expect(app.playback.get()).toMatchObject({ failed: true, loading: false, playing: false });
  app.playback.toggle();
  expect(app.playback.get()).toMatchObject({ failed: false, loading: true });
  app.report({});
  app.report({ playing: true });
  expect(app.playback.get()).toMatchObject({ failed: false, playing: true });
});
