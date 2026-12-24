// API types. The client imports these with `import type`, so nothing here may exist at runtime.
export interface Episode {
  id: string;
  title: string;
  audioUrl: string;
  publishedAt: string | null;
  durationSeconds: number | null;
}

export interface Feed {
  url: string;
  title: string;
  author: string | null;
  artworkUrl: string | null;
  episodes: Episode[];
}
