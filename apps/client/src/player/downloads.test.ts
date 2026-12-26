import type { TNativeDownload } from "@/player/downloader";
import { makeEpisode, makeTrack, openApp, resetDevice, server, type TApp } from "@/testing/app";

const a = makeTrack("a");
const b = makeTrack("b");
const DONE: Omit<TNativeDownload, "id"> = { received: 9, state: "done", total: 9 };
const SAVED_COPY = { headers: { Authorization: "Bearer token" }, uri: "/api/v1/episodes/a/audio" };
let app: TApp;

beforeEach(() => {
  resetDevice();
  app = openApp();
});

function saved(username = "tester") {
  return JSON.parse(localStorage.getItem(`downloads.${username}`) ?? "[]");
}

test("keeps up with Android and remembers it after a restart", async () => {
  app.downloads.start(a);
  expect(app.files.start).toHaveBeenCalledWith("a", [{ uri: a.audioUrl }, SAVED_COPY]);
  await app.setFiles([{ id: "a", received: 4, state: "downloading", total: 9 }]);
  expect(saved()).toMatchObject([{ received: 4, state: "downloading", total: 9 }]);

  app = openApp();
  await app.setFiles([{ id: "a", ...DONE }]);
  expect(saved()).toMatchObject([{ state: "done", track: a }]);
  expect(app.files.start).not.toHaveBeenCalled();
});

test("keeps showing progress between attempts", async () => {
  app.downloads.start(a);
  await app.setFiles([{ id: "a", received: 4, state: "downloading", total: 9 }]);
  await app.setFiles([{ id: "a", received: 0, state: "waiting", total: 0 }]);
  expect(saved()).toMatchObject([{ received: 4, state: "waiting", total: 9 }]);
});

test("starts again if Android doesn't know about an unfinished one", async () => {
  app.downloads.start(a);
  app.files.start.mockClear();
  await app.setFiles([]);
  expect(app.files.start).toHaveBeenCalledWith("a", [{ uri: a.audioUrl }, SAVED_COPY]);
});

test("forgets a finished one if its file is gone, but keeps failures", async () => {
  app.downloads.start(a);
  app.downloads.start(b);
  await app.setFiles([{ id: "a", ...DONE }, { error: "unavailable", id: "b", received: 0, state: "failed" }]);
  await app.setFiles([]);
  expect(saved()).toMatchObject([{ error: "unavailable", track: b }]);
});

test("saves the show notes, even if the server can't be reached at first", async () => {
  app.downloads.start(a);
  await app.setFiles([{ id: "a", ...DONE }]);
  expect(saved()[0].episode).toBeUndefined();
  server.replies["/episodes/a"] = () => makeEpisode("a");
  app.downloads.sync();
  await new Promise(setImmediate);
  expect(saved()[0].episode).toEqual(makeEpisode("a"));
});

describe("removing", () => {
  beforeEach(async () => {
    app.downloads.start(a);
    app.downloads.start(b);
    await app.setFiles([{ id: "a", ...DONE }, { id: "b", ...DONE }]);
  });

  test("happens when an episode is finished", () => {
    app.play(a);
    expect(app.lastSource()).toEqual({ uri: "file:///a" });
    app.report({ currentTime: 600, didJustFinish: true });
    expect(saved()).toMatchObject([{ track: b }]);
    expect(app.files.remove).toHaveBeenCalledWith("a");
    expect(app.files.remove).not.toHaveBeenCalledWith("b");
  });

  test("waits until the player is done with the file", async () => {
    app.play(a);
    app.downloads.remove("a");
    await app.downloads.refresh();
    expect(saved()).toMatchObject([{ track: b }]);
    expect(app.files.remove).not.toHaveBeenCalled();
    app.play(b);
    expect(app.files.remove).toHaveBeenCalledWith("a");
  });

  test("removes everything at once", () => {
    app.downloads.clear();
    expect(saved()).toEqual([]);
    expect(app.files.remove).toHaveBeenCalledTimes(2);
  });

  test("leaves nothing behind when signing out", () => {
    app.downloads.forget();
    expect(localStorage.getItem("downloads.tester")).toBeNull();
    expect(app.files.remove).toHaveBeenCalledTimes(2);
  });

  test("deletes files left over from someone else", async () => {
    app = openApp("friend");
    await app.setFiles([{ id: "a", ...DONE }]);
    expect(app.files.remove).toHaveBeenCalledWith("a");
    expect(saved()).toHaveLength(2); // Their own list isn't touched.
  });
});

test("an episode that was already played stays until it's finished again", async () => {
  app.progress.save("a", 0, true);
  app.downloads.start(a);
  await app.setFiles([{ id: "a", ...DONE }]);
  expect(saved()).toHaveLength(1);
  app.play(a);
  app.report({ currentTime: 30, playing: true });
  app.report({ currentTime: 30, playing: false });
  expect(saved()).toHaveLength(1);
  app.report({ currentTime: 600, didJustFinish: true });
  expect(saved()).toHaveLength(0);
});
