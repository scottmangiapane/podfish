import type { TEpisode } from "@/api/types";
import { formatDay } from "@/format";

// Shows with this many episodes in a day share one row, so they don't crowd out the rest.
const MIN_GROUP = 3;

export interface TDay {
  data: TEpisode[][];
  title: string;
}

/** Splits episodes, newest first, into days. Each row has one episode or a group from one podcast. */
export function groupByDay(episodes: TEpisode[]): TDay[] {
  const days: { byPodcast: Map<string, TEpisode[]>; episodes: TEpisode[]; title: string }[] = [];
  for (const episode of episodes) {
    const title = formatDay(episode.published_at);
    if (days.at(-1)?.title !== title) days.push({ byPodcast: new Map(), episodes: [], title });
    const day = days[days.length - 1];
    day.episodes.push(episode);
    day.byPodcast.set(episode.podcast_id, [...(day.byPodcast.get(episode.podcast_id) ?? []), episode]);
  }

  return days.map(({ byPodcast, episodes, title }) => ({
    data: episodes.flatMap((episode) => {
      const group = byPodcast.get(episode.podcast_id)!;
      if (group.length < MIN_GROUP) return [[episode]];
      return group[0] === episode ? [group] : [];
    }),
    title,
  }));
}
