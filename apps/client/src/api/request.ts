import { Platform } from "react-native";

import { session } from "@/session";

interface TOptions {
  body?: unknown;
  contentType?: string;
  method?: "DELETE" | "GET" | "POST" | "PUT";
  serverURL?: string;
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number) {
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
  try {
    response = await fetch(`${options.serverURL ?? serverURL}/api/v1${path}`, {
      body: typeof body === "string" || body === undefined ? body : JSON.stringify(body),
      credentials: Platform.OS === "web" ? "include" : "omit",
      headers,
      method,
    });
  } catch {
    throw new ApiError("Couldn't reach the server", 0);
  }

  const text = await response.text();
  const data = parse(text);
  if (!response.ok) {
    // Ignore replies to an old session if someone has signed in again since.
    if (response.status === 401 && session.get().user && session.get().token === token) session.clear();
    throw new ApiError(data?.error ?? "Something went wrong", response.status);
  }
  if (text && data === undefined) {
    throw new ApiError("That address isn't a podcast server", response.status);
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
