import type { TPodcast } from "@/api/types";

/** The names have to match the ones in scripts/update-popular.mjs. */
export const CATEGORIES = [
  "All",
  "Arts",
  "Business",
  "Comedy",
  "Education",
  "Fiction",
  "Health",
  "History",
  "Kids & family",
  "Leisure",
  "Music",
  "News",
  "Religion",
  "Science",
  "Society",
  "Sports",
  "Technology",
  "True crime",
  "TV & film",
];

/** Feed links can be private, so anything that looks like one is never searched for. */
export function isLink(text: string) {
  return /^(https?:|\S+:\/\/|[^\s/]+\.[^\s/]+\/)\S*$/i.test(text.trim());
}

/** Finds the podcast with this feed, if they're subscribed to it. */
export function findSubscribed(podcasts: TPodcast[] | undefined, rss: string) {
  const key = feedKey(rss);
  return podcasts?.find((podcast) => feedKey(podcast.rss) === key);
}

/** The same feed can be listed with http or https, or with a slash at the end. */
function feedKey(rss: string) {
  return rss.replace(/^https?:\/\/[^/]*/i, (origin) => origin.replace(/^https?:/i, "").toLowerCase()).replace(/\/$/, "");
}
