import { QueryClient, useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";

import { ApiError, request } from "@/api/request";
import type { TDevice, TEpisode, TImportResult, TPodcast, TUser } from "@/api/types";

const PAGE_SIZE = 50;
const SYNC_CHECK_MS = 5000;

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (count, error) => count < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      staleTime: 60_000,
    },
  },
});

export function useSubscriptions() {
  return useQuery({
    queryKey: ["subscriptions"],
    queryFn: () => request<TPodcast[]>("/subscriptions"),
    // Imported podcasts get their covers and episodes a little later.
    refetchInterval: (query) => query.state.data?.some(isSyncing) ? SYNC_CHECK_MS : false,
  });
}

export function useSubscription(id: string) {
  return useQuery({
    queryKey: ["subscriptions", id],
    queryFn: () => request<TPodcast>(`/subscriptions/${id}`),
    placeholderData: () =>
      queryClient.getQueryData<TPodcast[]>(["subscriptions"])?.find((podcast) => podcast.podcast_id === id),
    refetchInterval: (query) => query.state.data && isSyncing(query.state.data) ? SYNC_CHECK_MS : false,
  });
}

export function useEpisodes(podcast: TPodcast | undefined) {
  return useInfiniteQuery({
    enabled: podcast !== undefined,
    // Including the sync time reloads the list once new episodes have arrived.
    queryKey: ["episodes", podcast?.podcast_id, podcast?.last_sync_at],
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams({ limit: String(PAGE_SIZE), podcast_id: podcast!.podcast_id });
      if (pageParam) params.set("cursor", pageParam);
      return request<TEpisode[]>(`/episodes?${params}`);
    },
    initialPageParam: "",
    getNextPageParam: (page) => page.length === PAGE_SIZE ? page[page.length - 1].episode_id : undefined,
  });
}

export function useAddPodcast() {
  return useMutation({
    mutationFn: (rss: string) => request<TPodcast>("/subscriptions", { body: { rss }, method: "POST" }),
    onSuccess: refreshSubscriptions,
  });
}

export function useImportPodcasts() {
  return useMutation({
    mutationFn: (opml: string) =>
      request<TImportResult>("/subscriptions/import", { body: opml, contentType: "text/xml", method: "POST" }),
    onSuccess: refreshSubscriptions,
  });
}

export function useUnsubscribe() {
  return useMutation({
    mutationFn: (id: string) => request(`/subscriptions/${id}`, { method: "DELETE" }),
    onSuccess: refreshSubscriptions,
  });
}

export function useDevices() {
  return useQuery({ queryKey: ["devices"], queryFn: () => request<TDevice[]>("/sessions") });
}

export function useSignOutDevice() {
  return useMutation({
    mutationFn: (id: string) => request(`/sessions/${id}`, { method: "DELETE" }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["devices"] }),
  });
}

export function useUsers() {
  return useQuery({ queryKey: ["users"], queryFn: () => request<TUser[]>("/users") });
}

export function useAuthOptions(enabled: boolean) {
  return useQuery({
    enabled,
    queryKey: ["auth-options"],
    queryFn: () => request<{ email_reset_enabled: boolean }>("/auth/options"),
  });
}

function refreshSubscriptions() {
  return queryClient.invalidateQueries({ exact: true, queryKey: ["subscriptions"] });
}

function isSyncing(podcast: TPodcast) {
  return !podcast.last_sync_at && !podcast.last_sync_error;
}
