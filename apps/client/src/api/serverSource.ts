import { session } from "@/session";

export interface TSource {
  headers?: Record<string, string>;
  uri: string;
}

/** For images and audio, which load by themselves instead of with request. */
export function serverSource(path: string): TSource {
  const { serverURL, token } = session.get();
  return {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    uri: `${serverURL}/api/v1${path}`,
  };
}
