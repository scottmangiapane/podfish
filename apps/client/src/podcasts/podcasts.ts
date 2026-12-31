import type { TPodcast } from "@/api/types";

const DAY_MS = 24 * 60 * 60 * 1000;

/** New ones may not have a title yet. */
export function podcastName({ rss, title }: Pick<TPodcast, "rss" | "title">) {
  return title || rss;
}

/** Finds podcasts that have all of the words, in any order. The server does the same for episodes. */
export function filterPodcasts(podcasts: TPodcast[], search: string) {
  const words = simplify(search).split(/\s+/).filter(Boolean);
  return podcasts.filter(({ author, title }) => {
    const text = simplify(`${title} ${author}`);
    return words.every((word) => text.includes(word));
  });
}

/** Removes accents and capitals, so that "beyonce" finds "Beyoncé". */
function simplify(text: string) {
  return text.normalize("NFD").replace(/\p{Mn}/gu, "").toLowerCase();
}

/** Whether checking for new episodes has failed for long enough to tell them. Most failures fix themselves. */
export function isOutdated({ last_sync_at, last_sync_error }: Pick<TPodcast, "last_sync_at" | "last_sync_error">) {
  if (!last_sync_error) return false;
  return !last_sync_at || Date.now() - Date.parse(last_sync_at) > DAY_MS;
}
