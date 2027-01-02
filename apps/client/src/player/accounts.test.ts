import { makeTrack, openApp, resetDevice, server } from "@/testing/app";

const ANN = { user_id: "ann", username: "ann" };
const BEN = { user_id: "ben", username: "ben" };

beforeEach(resetDevice);

/** Ann has an episode in each list, and nothing has been sent yet. */
function openAnnsApp() {
  const app = openApp("ann");
  app.queue.playLast(makeTrack("queued"));
  app.progress.save("heard", 30);
  app.downloads.start(makeTrack("downloaded"));
  return app;
}

function contents({ downloads, progress, queue }: ReturnType<typeof openApp>) {
  return [queue.next()?.id, progress.get("heard").position, downloads.open("downloaded") !== undefined];
}

async function finishDownload(app: ReturnType<typeof openApp>) {
  await app.setFiles([{ id: "downloaded", received: 1, state: "done" } as never]);
}

test("people who share a device never see each other's lists", async () => {
  const app = openAnnsApp();
  await finishDownload(app);
  expect(contents(app)).toEqual(["queued", 30, true]);

  app.session.clear();
  expect(contents(app)).toEqual([undefined, 0, false]);
  app.session.start(BEN as never);
  expect(contents(app)).toEqual([undefined, 0, false]);
  app.queue.playLast(makeTrack("bens"));

  app.session.start(ANN as never);
  expect(app.queue.next()?.id).toBe("queued");
  expect(app.progress.get("heard").position).toBe(30);
});

test("a reply that arrives after someone else signs in is ignored", async () => {
  const app = openAnnsApp();
  await app.queue.sync();
  await app.progress.sync();
  let finish = () => {};
  const waiting = new Promise<void>((resolve) => (finish = resolve));
  server.replies["/queue/sync"] = async () => {
    await waiting;
    return { episodes: [], version: 5 };
  };
  server.replies["/progress/sync"] = async () => {
    await waiting;
    return { changes: [{ episode_id: "anns", played: true, position: 0 }], version: 5 };
  };
  const syncs = [app.queue.sync(), app.progress.sync()];
  await new Promise((resolve) => setTimeout(resolve));
  expect(server.requests).toHaveLength(2);

  app.session.start(BEN as never);
  app.queue.playLast(makeTrack("bens"));
  app.progress.save("heard", 7);
  server.replies = {};
  finish();
  await Promise.all(syncs);
  expect(app.queue.next()?.id).toBe("bens");
  expect(app.progress.get("heard").position).toBe(7);
  expect(app.progress.get("anns").played).toBe(false);

  // Ann's changes weren't confirmed, so they're still there to be sent again.
  app.session.start(ANN as never);
  expect(app.queue.next()?.id).toBe("queued");
  expect(app.progress.get("heard").position).toBe(30);
});

test("signing out removes only that person's lists", () => {
  const app = openAnnsApp();
  app.session.start(BEN as never);
  app.queue.playLast(makeTrack("bens"));
  app.downloads.forget();
  app.progress.forget();
  app.queue.forget();
  app.session.clear();

  expect(openApp("ben").queue.next()).toBeUndefined();
  expect(openApp("ann").queue.next()?.id).toBe("queued");
  expect(openApp("ann").progress.get("heard").position).toBe(30);
});
