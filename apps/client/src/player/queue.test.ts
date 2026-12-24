import { makeEpisode, makeTrack, openApp, resetDevice, server, type TApp } from "@/testing/app";

const [a, b, c] = ["a", "b", "c"].map(makeTrack);
let app: TApp;

beforeEach(() => {
  resetDevice();
  app = openApp();
});

function ids(from = app) {
  const result: string[] = [];
  for (let next = from.queue.next(); next; next = from.queue.next()) {
    result.push(next.id);
    from.queue.remove(next.id);
  }
  return result;
}

test("adds episodes first, last, or after another", () => {
  app.queue.playLast(a);
  app.queue.insert(b);
  app.queue.insert(c, "b");
  expect(ids()).toEqual(["b", "c", "a"]);
});

test("adding an episode again moves it", () => {
  [a, b, c].forEach((track) => app.queue.playLast(track));
  app.queue.playLast(a);
  app.queue.insert(c);
  expect(ids()).toEqual(["c", "b", "a"]);
});

test("changes made offline survive a restart and are combined with the server's", async () => {
  app.queue.playLast(a);
  await app.queue.sync();
  app = openApp();
  server.replies["/queue/sync"] = () => ({ episodes: [makeEpisode("b"), makeEpisode("a")], version: 7 });
  await app.queue.sync();
  await app.queue.sync();
  expect(server.requests[0].body).toEqual({ changes: [{ action: "append", episode_id: "a" }], version: 0 });
  expect(server.requests[1].body).toEqual({ changes: [], version: 7 });
  server.replies = {};
  expect(ids()).toEqual(["b", "a"]);
});

test("a change made during a sync isn't lost", async () => {
  let requests = 0;
  server.replies["/queue/sync"] = () => {
    if (++requests === 1) app.queue.playLast(c);
    return { episodes: ["a", ...(requests > 1 ? ["c"] : [])].map(makeEpisode), version: requests };
  };
  app.queue.playLast(a);
  await app.queue.sync();
  expect(server.requests[1].body.changes).toEqual([{ action: "append", episode_id: "c" }]);
  server.replies = {};
  expect(ids()).toEqual(["a", "c"]);
});
