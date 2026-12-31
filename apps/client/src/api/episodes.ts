import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useFocusEffect } from "expo-router";
import { useCallback, useState } from "react";

import { request } from "@/api/request";
import { SAVE_CHECK_MS } from "@/api/saving";
import type { TEpisode, TEpisodeDetails, TPlayedEpisode, TPodcast } from "@/api/types";
import { downloads } from "@/player/downloads";
import { progress } from "@/player/progress";

const PAGE_SIZE = 50;

export function useEpisodes(podcast: TPodcast | undefined, isOldestFirst: boolean) {
  return useInfiniteQuery({
    ...pagesOf({ podcast_id: podcast?.podcast_id ?? "", sort: isOldestFirst ? "asc" : "desc" }),
    enabled: podcast !== undefined,
    // Including the sync time reloads the list once new episodes have arrived.
    queryKey: ["episodes", podcast?.podcast_id, podcast?.last_sync_at, isOldestFirst],
    refetchInterval: (query) => query.state.data?.pages.some((page) => page.some(isWaiting)) ? SAVE_CHECK_MS : false,
  });
}

/** Finds episodes by title. */
export function useEpisodeSearch(search: string) {
  return useInfiniteQuery({
    ...pagesOf({ search }),
    enabled: search !== "",
    placeholderData: keepPreviousData, // Keeps the list from flashing while typing.
    queryKey: ["episodes", "search", search],
  });
}

function pagesOf(filter: { podcast_id: string; sort: "asc" | "desc" } | { search: string }) {
  return {
    getNextPageParam: (page: TEpisode[]) => page.length === PAGE_SIZE ? page[page.length - 1].episode_id : undefined,
    initialPageParam: "",
    queryFn: ({ pageParam }: { pageParam: string }) => {
      const params = new URLSearchParams({ ...filter, cursor: pageParam, limit: String(PAGE_SIZE) });
      return request<TEpisode[]>(`/episodes?${params}`);
    },
  };
}

export function useEpisode(id: string) {
  const saved = downloads.use(({ items }) => items.find(({ track }) => track.id === id)?.episode);
  // Finishing an episode removes its download, but someone may still be reading.
  const [opened, setOpened] = useState(saved);
  if (saved && saved !== opened) setOpened(saved);
  const { data = saved ?? (opened?.episode_id === id ? opened : undefined), error, isFetching, refetch } = useQuery({
    queryKey: ["episodes", "details", id],
    queryFn: () => request<TEpisodeDetails>(`/episodes/${id}`),
    refetchInterval: (query) => query.state.data && isWaiting(query.state.data) ? SAVE_CHECK_MS : false,
  });
  return { data, error, isFetching, refetch };
}

export function useNewEpisodes() {
  return useEpisodeList<TEpisode>("new");
}

export function useEpisodesInProgress() {
  return useEpisodeList<TEpisode>("in-progress");
}

export function useHistory() {
  return useEpisodeList<TPlayedEpisode>("history");
}

function useEpisodeList<T>(list: "history" | "in-progress" | "new") {
  const query = useQuery({
    queryKey: ["episodes", list],
    queryFn: async () => {
      // These lists depend on what's been played, so the server has to know about it first.
      await progress.sync();
      return request<T[]>(`/episodes/${list}`);
    },
  });
  const { refetch } = query;
  // Tabs stay open in the background, so going back to one doesn't reload it otherwise.
  useFocusEffect(useCallback(() => void refetch(), [refetch]));
  return query;
}

function isWaiting({ save_state }: TEpisode) {
  return save_state === "waiting";
}
