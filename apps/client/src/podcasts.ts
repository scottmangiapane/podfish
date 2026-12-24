import type { TPodcast } from "@/api/types";

export function filterPodcasts(podcasts: TPodcast[], search: string) {
  const words = search.trim().toLowerCase();
  if (!words) return podcasts;
  return podcasts.filter(({ author, title }) => `${title} ${author}`.toLowerCase().includes(words));
}
