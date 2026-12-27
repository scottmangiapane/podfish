import type { TPodcast } from "@/api/types";

/** The values are Podcast Index's names, which split some of these up. */
export const CATEGORIES = [
  { label: "All", value: "" },
  { label: "Arts", value: "Arts" },
  { label: "Business", value: "Business" },
  { label: "Comedy", value: "Comedy" },
  { label: "Education", value: "Education" },
  { label: "Fiction", value: "Fiction" },
  { label: "Health", value: "Health,Fitness" },
  { label: "History", value: "History" },
  { label: "Kids & family", value: "Kids,Family" },
  { label: "Leisure", value: "Leisure" },
  { label: "Music", value: "Music" },
  { label: "News", value: "News" },
  { label: "Religion", value: "Religion,Spirituality" },
  { label: "Science", value: "Science" },
  { label: "Society", value: "Society,Culture" },
  { label: "Sports", value: "Sports" },
  { label: "Technology", value: "Technology" },
  { label: "True crime", value: "True Crime" },
  { label: "TV & film", value: "TV,Film" },
];

/** Such as "en,en-us", since podcasts can be listed under either. */
export function deviceLanguages(locale = Intl.DateTimeFormat().resolvedOptions().locale) {
  const full = locale.toLowerCase();
  return [...new Set([full.split("-")[0], full])].join(",");
}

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
