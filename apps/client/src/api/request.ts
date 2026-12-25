import { Platform } from "react-native";

import { connection } from "@/connection";
import { session } from "@/session";

interface TOptions {
  body?: unknown;
  contentType?: string;
  method?: "DELETE" | "GET" | "POST" | "PUT";
  serverURL?: string;
}

const SLOW_MS = 10_000;

export class ApiError extends Error {
  constructor(message: string, readonly status: number /* 0 if the server didn't answer */) {
    super(message);
  }
}

export async function request<T = void>(path: string, options: TOptions = {}): Promise<T> {
  const { body, contentType = "application/json", method = "GET" } = options;
  const { serverURL, token } = session.get();
  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = contentType;
  if (token) headers.Authorization = `Bearer ${token}`;

  let response: Response;
  let text: string;
  // Away from home, a request can hang for minutes. It may still work, so it isn't canceled.
  const timer = setTimeout(() => connection.set(false), SLOW_MS);
  try {
    response = await fetch(`${options.serverURL ?? serverURL}/api/v1${path}`, {
      body: typeof body === "string" || body === undefined ? body : JSON.stringify(body),
      credentials: Platform.OS === "web" ? "include" : "omit",
      headers,
      method,
    });
    text = await response.text();
  } catch {
    connection.set(false);
    throw new ApiError(options.serverURL ? "Couldn't connect to that address" : "Couldn't connect", 0);
  } finally {
    clearTimeout(timer);
  }

  const data = parse(text);
  const isAnswer = text === "" || data !== undefined; // Anything else is from something in between, like a proxy.
  connection.set(isAnswer);
  if (!isAnswer) throw new ApiError(options.serverURL ? "That address isn't a podcast server" : "Couldn't connect", 0);
  if (!response.ok) {
    // Ignore replies to an old session if someone has signed in again since.
    if (response.status === 401 && session.get().user && session.get().token === token) session.clear();
    throw new ApiError(data?.error ?? "Something went wrong", response.status);
  }
  return data as T;
}

function parse(text: string) {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
