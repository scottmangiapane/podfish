import { Platform } from "react-native";

import { queryClient } from "@/api/queryClient";
import { request } from "@/api/request";
import type { TUser } from "@/api/types";
import { downloads } from "@/player/downloads";
import { playback } from "@/player/playback";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";
import { syncAll } from "@/player/sync";
import { search } from "@/search";
import { session } from "@/session";

interface TSessionResponse {
  token?: string;
  user: TUser;
}

const isWeb = Platform.OS === "web";

export async function signIn(username: string, password: string, rememberMe: boolean, serverURL?: string) {
  const res = await request<TSessionResponse>("/auth/sign-in", {
    body: { username, password, ...sessionOptions(rememberMe) },
    method: "POST",
    serverURL,
  });
  if (serverURL !== undefined) session.setServerURL(serverURL);
  session.start(res.user, res.token);
}

export async function signUp(token: string, username: string, password: string) {
  checkNewPassword(password);
  const res = await request<TSessionResponse>("/auth/sign-up", {
    body: { token, username, password, ...sessionOptions(true) },
    method: "POST",
  });
  playback.unload(); // Someone else may have been signed in.
  session.start(res.user, res.token);
}

/** Forcing it skips the server, which may be gone for good. */
export async function signOut(force: boolean) {
  playback.unload();
  if (!force) {
    await syncAll();
    await request("/auth/sign-out", { method: "POST" });
  }
  downloads.forget();
  progress.forget();
  queue.forget();
  session.clear();
}

/** Gets the latest about the user, such as whether they've become trusted. */
export async function refreshUser() {
  const user = await request<TUser>("/users/me");
  // They may have signed out in the meantime, or someone else may have signed in.
  if (user.user_id === session.get().user?.user_id) session.setUser(user);
}

export async function changePassword(current: string, next: string) {
  if (!current) throw new Error("Enter your current password");
  checkNewPassword(next);
  await request("/users/me/password", { body: { current_password: current, new_password: next }, method: "PUT" });
}

/** The token is from a reset link. */
export async function resetPassword(token: string, password: string) {
  checkNewPassword(password);
  await request("/auth/reset-password", { body: { password, token }, method: "POST" });
  session.clear(); // The server signs out every device.
}

/** Clears everything that belongs to the previous user. */
export function reset() {
  playback.unload();
  queryClient.clear();
  search.setText("");
}

function checkNewPassword(password: string) {
  if (password.length < 8) throw new Error("Your password needs at least 8 characters");
}

/** Adds https:// unless the address says otherwise, so passwords aren't sent in the clear by accident. */
export function parseServerURL(input: string) {
  const address = input.trim().replace(/\/+$/, "");
  return /^https?:\/\//i.test(address) ? address : `https://${address}`;
}

function sessionOptions(rememberMe: boolean) {
  return { device_name: deviceName(), remember_me: rememberMe, use_token: !isWeb };
}

function deviceName() {
  if (Platform.OS === "android") {
    const { Brand, Model } = Platform.constants;
    const brand = Brand.charAt(0).toUpperCase() + Brand.slice(1);
    return `${brand} ${Model}`.slice(0, 100);
  }
  if (!isWeb) return Platform.OS === "ios" ? "iPhone or iPad" : Platform.OS;

  const agent = navigator.userAgent;
  const browser = [["Edg/", "Edge"], ["Firefox/", "Firefox"], ["Chrome/", "Chrome"], ["Safari/", "Safari"]]
    .find(([key]) => agent.includes(key))?.[1] ?? "Browser";
  const system = [["Android", "Android"], ["iPhone", "iPhone"], ["iPad", "iPad"], ["Mac OS", "Mac"], ["Windows", "Windows"], ["Linux", "Linux"]]
    .find(([key]) => agent.includes(key))?.[1];
  return system ? `${browser} on ${system}` : browser;
}
