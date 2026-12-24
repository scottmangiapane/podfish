import { requireOptionalNativeModule } from "expo";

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
  start(id: string, url: string): void;
}

/** Our own Android module, in modules/downloader. It's null on other platforms. */
export const downloader = requireOptionalNativeModule<TDownloader>("Downloader");
