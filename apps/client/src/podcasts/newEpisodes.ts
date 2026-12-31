import type { TEpisode } from "@/api/types";
import { splitByDay } from "@/podcasts/days";

// Shows with this many episodes in a day share one row, so they don't crowd out the rest.
const MIN_GROUP = 3;

/** Splits episodes, newest first, into days. Each row has one episode or a group from one podcast. */
export function groupByDay(episodes: TEpisode[]) {
  return splitByDay(episodes, ({ published_at }) => published_at).map(({ data, title }) => ({
    data: data.flatMap((episode) => {
      const group = data.filter(({ podcast_id }) => podcast_id === episode.podcast_id);
      if (group.length < MIN_GROUP) return [[episode]];
      return group[0] === episode ? [group] : [];
    }),
    title,
  }));
}
