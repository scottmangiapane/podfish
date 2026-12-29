import { makeEpisode, makeTrack, openApp, resetDevice, server, type TApp } from "@/testing/app";

const HOUR = 60 * 60_000;
const a = makeTrack("a");
let app: TApp;

beforeEach(async () => {
  jest.useFakeTimers();
  resetDevice();
  server.replies["/episodes/a/next"] = () => [makeEpisode("b"), makeEpisode("c")];
  server.replies["/episodes/b/next"] = () => [makeEpisode("c")];
  server.replies["/progress/sync"] = () => ({ changes: [], version: 1 });
  app = openApp();
  app.play(a);
  await settle();
});

afterEach(() => jest.useRealTimers());

const settle = () => jest.advanceTimersByTimeAsync(1);
const finish = () => app.report({ currentTime: 600, didJustFinish: true });
const playing = () => app.playback.get().track?.id;

async function load() {
  app.report({});
  app.report({ duration: 600, playing: true });
  await settle();
}

test("keeps playing the same podcast", async () => {
  finish();
  expect(playing()).toBe("b");
  expect(app.lastSource()).toEqual({ uri: "https://example.com/b.mp3" });
  await load();
  finish();
  expect(playing()).toBe("c");
});

test("the queue goes first", () => {
  app.queue.playLast(makeTrack("queued"));
  finish();
  expect(playing()).toBe("queued");
});

test("skips what was finished in the meantime, and continues what was started", () => {
  app.progress.save("b", 0, true);
  app.progress.save("c", 90);
  finish();
  expect(app.playback.get()).toMatchObject({ position: 90, track: { id: "c" } });
});

test("stops when it's turned off, also after a restart", async () => {
  app.setAutoplay(false);
  finish();
  expect(playing()).toBeUndefined();
  app = openApp();
  app.play(a);
  await settle();
  finish();
  expect(playing()).toBeUndefined();
});

test("marking a paused episode as played doesn't start another", () => {
  app.report({ currentTime: 5, playing: false });
  app.playback.setPlayed("a", true);
  expect(playing()).toBeUndefined();
});

test("the sleep timer gets the next episode ready without starting it", () => {
  app.playback.setSleepTimer("end-of-episode");
  app.audio.play.mockClear();
  finish();
  expect(app.playback.get()).toMatchObject({ playing: false, track: { id: "b" } });
  expect(app.audio.play).not.toHaveBeenCalled();
});

test("tries again if it couldn't connect", async () => {
  const reply = server.replies["/episodes/b/next"];
  delete server.replies["/episodes/b/next"];
  app.play(makeTrack("b"));
  await settle();
  server.replies["/episodes/b/next"] = reply;
  jest.advanceTimersByTime(31_000);
  app.report({ currentTime: 31, playing: true });
  await settle();
  finish();
  expect(playing()).toBe("c");
});

describe("after three hours without using the player", () => {
  /** Like Android, this pauses just before it finishes. */
  function finishLater(hours: number) {
    jest.advanceTimersByTime(hours * HOUR);
    app.report({ currentTime: 600, playing: false });
    finish();
  }

  test("the next episode is ready but doesn't start", async () => {
    finishLater(2);
    expect(playing()).toBe("b");
    await load();
    app.audio.play.mockClear();
    finishLater(1);
    expect(app.playback.get()).toMatchObject({ playing: false, track: { id: "c" } });
    expect(app.audio.play).not.toHaveBeenCalled();
    app.playback.toggle();
    expect(app.audio.play).toHaveBeenCalled();
  });

  test("the queue still plays", () => {
    app.queue.playLast(makeTrack("queued"));
    app.audio.play.mockClear();
    finishLater(4);
    expect(playing()).toBe("queued");
    expect(app.audio.play).toHaveBeenCalled();
  });

  test("pausing and playing from the lock screen counts as using it", () => {
    jest.advanceTimersByTime(2 * HOUR);
    app.report({ currentTime: 300, playing: false });
    app.report({ currentTime: 300, playing: true });
    app.audio.play.mockClear();
    finishLater(2);
    expect(app.audio.play).toHaveBeenCalled();
  });

  test("a slow connection doesn't", () => {
    jest.advanceTimersByTime(2 * HOUR);
    app.report({ currentTime: 300, isBuffering: true, playing: false });
    app.report({ currentTime: 300, playing: true });
    app.audio.play.mockClear();
    finishLater(2);
    expect(app.playback.get().playing).toBe(false);
    expect(app.audio.play).not.toHaveBeenCalled();
  });
});
