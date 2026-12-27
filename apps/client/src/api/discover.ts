import { keepPreviousData, useQuery } from "@tanstack/react-query";
import type { Href } from "expo-router";

import { queryClient } from "@/api/queryClient";
import { ApiError, request } from "@/api/request";
import type { TFoundPodcast, TPodcastPreview } from "@/api/types";
import { deviceLanguages } from "@/discover";

const LISTS = ["discover", "lists"];

/** Whether the server has a key for finding podcasts, or undefined until we know. */
export function useCanDiscover() {
  return useQuery({ queryKey: ["discover"], queryFn: getStatus }).data?.is_enabled;
}

async function getStatus() {
  try {
    return await request<{ is_enabled: boolean }>("/discover");
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return { is_enabled: false }; // The server is older.
    throw error;
  }
}

/** The page for adding podcasts. */
export function useAddHref(): Href {
  return useCanDiscover() ? "/discover" : "/add";
}

export function useDiscoverSearch(words: string) {
  return useQuery({
    enabled: words !== "",
    placeholderData: keepPreviousData, // Keeps the list from flashing while typing.
    queryFn: () => request<TFoundPodcast[]>(`/discover/search?${new URLSearchParams({ q: words })}`),
    queryKey: [...LISTS, "search", words],
  });
}

export function useTrending(categories: string) {
  const params = new URLSearchParams({ categories, languages: deviceLanguages() });
  return useQuery({
    queryFn: () => request<TFoundPodcast[]>(`/discover/trending?${params}`),
    queryKey: [...LISTS, "trending", categories],
  });
}

export function usePodcastPreview(id: string) {
  const query = useQuery({
    queryFn: () => request<TPodcastPreview>(`/discover/podcasts/${id}`),
    queryKey: ["discover", "podcasts", id],
  });
  return { ...query, podcast: query.data ?? findInLists(id) };
}

/** Reading the feed can take a while, so this is shown until then. */
function findInLists(id: string) {
  return queryClient.getQueriesData<TFoundPodcast[]>({ queryKey: LISTS })
    .flatMap(([, podcasts]) => podcasts ?? [])
    .find((podcast) => String(podcast.id) === id);
}
