import type { TPodcast } from "@/api/types";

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
