import { requireOptionalNativeModule } from "expo";

import type { TSource } from "@/api/serverSource";

export type TDownloadState = "waiting" | "downloading" | "done" | "failed";

export interface TNativeDownload {
  error?: "space" | "unavailable" | null;
  id: string;
  received: number; // in bytes, like the total
  state: TDownloadState;
  total?: number; // 0 if it isn't known
}

interface TDownloader {
  getAll(): Promise<TNativeDownload[]>;
  getUri(id: string): string | null;
  remove(id: string): void;
  /** Tries the sources in order. */
  start(id: string, sources: TSource[]): void;
}

/** Our own Android module, in modules/downloader. It's null on other platforms. */
export const downloader = requireOptionalNativeModule<TDownloader>("Downloader");
