import { describeTime } from "@/player/progress";
import { openApp, resetDevice, server, type TApp } from "@/testing/app";

let app: TApp;

beforeEach(() => {
  resetDevice();
  app = openApp();
});

test("listening offline is sent once the server can be reached", async () => {
  app.progress.save("a", 30.9);
  await app.progress.sync();
  app = openApp();
  expect(app.progress.get("a")).toEqual({ played: false, position: 30 });

  server.replies["/progress/sync"] = () => ({ changes: [], version: 1 });
  await app.progress.sync();
  await app.progress.sync();
  expect(server.requests[0].body).toMatchObject({ changes: [{ episode_id: "a", position: 30 }], since: 0 });
  expect(server.requests[1].body).toEqual({ changes: [], since: 1 });
});

test("a change made during a sync is sent with the next one", async () => {
  let requests = 0;
  server.replies["/progress/sync"] = async () => {
    if (++requests === 1) {
      await new Promise((resolve) => setTimeout(resolve, 5));
      app.progress.save("a", 40);
    }
    return { changes: [{ episode_id: "a", played: false, position: 30 }], version: requests };
  };
  app.progress.save("a", 30);
  await app.progress.sync();
  expect(app.progress.get("a").position).toBe(40);
  await app.progress.sync();
  expect(server.requests[1].body.changes).toMatchObject([{ position: 40 }]);
});

test("picks up what another device changed", async () => {
  const listener = jest.fn();
  app.progress.onRemoteChange(listener);
  server.replies["/progress/sync"] = () => ({ changes: [{ episode_id: "a", played: true, position: 0 }], version: 2 });
  await app.progress.sync();
  await app.progress.sync();
  expect(app.progress.get("a").played).toBe(true);
  expect(listener).toHaveBeenCalledTimes(1);
  expect(listener).toHaveBeenCalledWith(["a"]);
});

test("keeps the last duration if the server doesn't send one", async () => {
  app.progress.save("a", 30, false, { duration: 660 });
  server.replies["/progress/sync"] = () => ({ changes: [{ episode_id: "a", played: false, position: 50 }], version: 1 });
  await app.progress.sync();
  await app.progress.sync();
  expect(server.requests[0].body.changes).toMatchObject([{ duration: 660, position: 30 }]);
  expect(app.progress.get("a")).toEqual({ duration: 660, played: false, position: 50 });
});

test("sends a long list in parts", async () => {
  for (let i = 0; i < 250; i++) app.progress.save(`episode-${i}`, 10);
  server.replies["/progress/sync"] = () => ({ changes: [], version: 1 });
  await app.progress.sync();
  expect(server.requests.map(({ body }) => body.changes.length)).toEqual([200, 50]);
});

test("people sharing a device have their own progress", async () => {
  app.progress.save("a", 30);
  app = openApp("friend");
  expect(app.progress.get("a").position).toBe(0);
  app = openApp();
  expect(app.progress.get("a").position).toBe(30);
});

test("describes how much is left, using the real length once it's known", () => {
  expect(describeTime(600, undefined)).toBe("10 min");
  expect(describeTime(600, { played: false, position: 300 })).toBe("5 min left");
  expect(describeTime(600, { duration: 900, played: false, position: 300 })).toBe("10 min left");
  expect(describeTime(600, { played: true, position: 0 })).toBe("Played");
  expect(describeTime(0, undefined)).toBe("");
});
