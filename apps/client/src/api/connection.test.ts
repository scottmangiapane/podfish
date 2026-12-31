import { onlineManager, QueryObserver } from "@tanstack/react-query";
import { AppState } from "react-native";

import { queryClient } from "@/api/queryClient";
import { request } from "@/api/request";
import { connection } from "@/connection";
import { session } from "@/session";
import { resetDevice, server } from "@/testing/app";

const isConnected = () => connection.get().isConnected;

beforeEach(() => {
  resetDevice();
  connection.set(true);
});

afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
});

test("notices when the server can't be reached, and when it can again", async () => {
  await expect(request("/a")).rejects.toThrow("Couldn't connect");
  expect(isConnected()).toBe(false);
  server.replies["/a"] = () => ({});
  await request("/a");
  expect(isConnected()).toBe(true);
});

test("a page from a proxy or Wi-Fi sign-in doesn't count as an answer", async () => {
  session.setUser({ user_id: "tester", username: "tester" } as never);
  jest.mocked(fetch).mockResolvedValueOnce({ ok: false, status: 401, text: async () => "<html>" } as Response);
  await expect(request("/a")).rejects.toThrow("Couldn't connect");
  expect(isConnected()).toBe(false);
  expect(session.get().user).not.toBeNull(); // Only the server can sign someone out.
});

test("an error from the server does", async () => {
  jest.mocked(fetch).mockResolvedValueOnce({ ok: false, status: 500, text: async () => '{"error":"Oops"}' } as Response);
  await expect(request("/a")).rejects.toThrow("Oops");
  expect(isConnected()).toBe(true);
});

test("doesn't wait forever for an answer, but still accepts a late one", async () => {
  jest.useFakeTimers();
  server.replies["/a"] = () => new Promise((resolve) => setTimeout(() => resolve({ late: true }), 30_000));
  const reply = request("/a");
  await jest.advanceTimersByTimeAsync(9_000);
  expect(isConnected()).toBe(true);
  await jest.advanceTimersByTimeAsync(1_000);
  expect(isConnected()).toBe(false);
  await jest.advanceTimersByTimeAsync(20_000);
  await expect(reply).resolves.toEqual({ late: true });
  expect(isConnected()).toBe(true);
});

test("ignores failures in the background", async () => {
  const before = AppState.currentState;
  AppState.currentState = "background";
  await expect(request("/a")).rejects.toThrow();
  AppState.currentState = before;
  expect(isConnected()).toBe(true);
});

test("failed pages load again once there's a connection", async () => {
  const page = new QueryObserver(queryClient, { queryFn: () => request("/page"), queryKey: ["page"], retry: false });
  const close = page.subscribe(() => {});
  await new Promise(setImmediate);
  expect(page.getCurrentResult().status).toBe("error");
  server.replies = { "/other": () => ({}), "/page": () => "loaded" };
  await request("/other");
  await new Promise(setImmediate);
  expect(page.getCurrentResult().data).toBe("loaded");
  close();
  queryClient.clear();
});

test("pages say so when the browser is offline, instead of loading forever", async () => {
  onlineManager.setOnline(false);
  const page = new QueryObserver(queryClient, { queryFn: () => request("/page"), queryKey: ["page"], retry: false });
  const close = page.subscribe(() => {});
  await new Promise(setImmediate);
  expect(page.getCurrentResult().status).toBe("error");
  expect(isConnected()).toBe(false);
  close();
  onlineManager.setOnline(true);
  queryClient.clear();
});
