import { focusManager, keepPreviousData, QueryClient, type Query, useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";
import { useFocusEffect } from "expo-router";
import { useCallback, useState } from "react";
import { AppState, Platform } from "react-native";

import { ApiError, request } from "@/api/request";
import type { TDevice, TEpisode, TEpisodeDetails, TImportResult, TInvite, TPodcast, TSaveMode, TSaving, TUser } from "@/api/types";
import { connection } from "@/connection";
import { downloads } from "@/player/downloads";
import { progress } from "@/player/progress";
import { queue } from "@/player/queue";

const PAGE_SIZE = 50;
const SYNC_CHECK_MS = 5000;
const SAVE_CHECK_MS = 10_000;

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (count, error) => count < 2 && !(error instanceof ApiError && error.status >= 400 && error.status < 500),
      staleTime: 60_000,
    },
  },
});

// Browsers already reload old or failed pages when someone comes back to them.
if (Platform.OS !== "web") {
  AppState.addEventListener("change", (state) => focusManager.setFocused(state === "active"));
}

// Pages that couldn't load try again by themselves.
connection.subscribe(() => {
  if (!connection.get().isConnected) return;
  void queryClient.refetchQueries({ predicate: isUnanswered, type: "active" });
});

function isUnanswered({ state: { error } }: Query) {
  return error instanceof ApiError && error.status === 0;
}

/** Whether the server is new and has no accounts yet. */
export function useNeedsSetup(enabled: boolean) {
  return useQuery({
    enabled,
    queryKey: ["setup"],
    queryFn: () => request<{ needs_setup: boolean }>("/auth/setup"),
    staleTime: 0,
  }).data?.needs_setup ?? false;
}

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
    refetchInterval: (query) => query.state.data?.pages.some((page) => page.some(isWaiting)) ? SAVE_CHECK_MS : false,
  });
}

/** Finds episodes by title. */
export function useEpisodeSearch(search: string) {
  return useInfiniteQuery({
    enabled: search !== "",
    queryKey: ["episodes", "search", search],
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams({ limit: String(PAGE_SIZE), search });
      if (pageParam) params.set("cursor", pageParam);
      return request<TEpisode[]>(`/episodes?${params}`);
    },
    initialPageParam: "",
    getNextPageParam: (page) => page.length === PAGE_SIZE ? page[page.length - 1].episode_id : undefined,
    placeholderData: keepPreviousData, // Keeps the list from flashing while typing.
  });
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
  return useEpisodeList("new");
}

export function useEpisodesInProgress() {
  return useEpisodeList("in-progress");
}

function useEpisodeList(list: "in-progress" | "new") {
  const query = useQuery({
    queryKey: ["episodes", list],
    queryFn: async () => {
      // Both lists depend on what's been played, so the server has to know about it first.
      await progress.sync();
      return request<TEpisode[]>(`/episodes/${list}`);
    },
  });
  const { refetch } = query;
  // Tabs stay open in the background, so going back to one doesn't reload it otherwise.
  useFocusEffect(useCallback(() => void refetch(), [refetch]));
  return query;
}

export function useHideNew() {
  return useMutation({
    mutationFn: ({ hide, id }: { hide: boolean; id: string }) =>
      request<TPodcast>(`/subscriptions/${id}`, { body: { hide_new: hide }, method: "PUT" }),
    onMutate: ({ hide, id }) => {
      queryClient.setQueryData<TPodcast[]>(["subscriptions"], (podcasts) =>
        podcasts?.map((podcast) => podcast.podcast_id === id ? { ...podcast, hide_new: hide } : podcast));
    },
    onSettled: () => Promise.all([
      refreshSubscriptions(),
      queryClient.invalidateQueries({ queryKey: ["episodes", "new"] }),
    ]),
  });
}

export function useAddPodcast() {
  return useMutation({
    mutationFn: async (rss: string) => {
      if (!rss) throw new Error("Enter the podcast's RSS link");
      return request<TPodcast>("/subscriptions", { body: { rss }, method: "POST" });
    },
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
    onSuccess: () => {
      void queue.sync(); // The server also takes its episodes out of the queue.
      return refreshSubscriptions();
    },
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

export function useRemoveUser() {
  return useMutation({
    mutationFn: (id: string) => request(`/users/${id}`, { method: "DELETE" }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useTrustUser() {
  return useMutation({
    mutationFn: ({ id, trusted }: { id: string; trusted: boolean }) =>
      request(`/users/${id}`, { body: { is_trusted: trusted }, method: "PUT" }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useSaving() {
  return useQuery({
    queryKey: ["saving"],
    queryFn: () => request<TSaving>("/saving"),
    refetchInterval: (query) => query.state.data?.podcasts.some(({ waiting }) => waiting > 0) ? SAVE_CHECK_MS : false,
    staleTime: 0,
  });
}

export function useSaveEpisode() {
  return useMutation({
    mutationFn: (id: string) => request(`/saving/episodes/${id}`, { method: "POST" }),
    onSettled: refreshSaving,
  });
}

export function useDeleteSavedEpisode() {
  return useMutation({
    mutationFn: (id: string) => request(`/saving/episodes/${id}`, { method: "DELETE" }),
    onSettled: refreshSaving,
  });
}

export function useSavePodcast() {
  return useMutation({
    mutationFn: ({ id, mode }: { id: string; mode: TSaveMode }) =>
      request(`/saving/podcasts/${id}`, { body: { mode }, method: "PUT" }),
    onSettled: refreshSaving,
  });
}

export function useDeleteSavedPodcast() {
  return useMutation({
    mutationFn: (id: string) => request(`/saving/podcasts/${id}`, { method: "DELETE" }),
    onSettled: refreshSaving,
  });
}

export function useRetrySaving() {
  return useMutation({
    mutationFn: (id: string) => request(`/saving/podcasts/${id}/retry`, { method: "POST" }),
    onSettled: refreshSaving,
  });
}

export function useInvites() {
  return useQuery({ queryKey: ["invites"], queryFn: () => request<TInvite[]>("/invites") });
}

export function useCancelInvite() {
  return useMutation({
    mutationFn: (id: string) => request(`/invites/${id}`, { method: "DELETE" }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["invites"] }),
  });
}

function refreshSubscriptions() {
  return queryClient.invalidateQueries({ exact: true, queryKey: ["subscriptions"] });
}

function refreshSaving() {
  return Promise.all(["episodes", "saving", "subscriptions"].map((key) => queryClient.invalidateQueries({ queryKey: [key] })));
}

function isWaiting({ save_state }: TEpisode) {
  return save_state === "waiting";
}

function isSyncing(podcast: TPodcast) {
  return !podcast.last_sync_at && !podcast.last_sync_error;
}
