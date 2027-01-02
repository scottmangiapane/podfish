import { useMutation, useQuery } from "@tanstack/react-query";

import { queryClient } from "@/api/queryClient";
import { request } from "@/api/request";
import type { TImportResult, TPodcast } from "@/api/types";
import { queue } from "@/player/queue";

const SYNC_CHECK_MS = 5000;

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

/** For everyone who follows it. */
export function useCheckFeed() {
  return useMutation({
    mutationFn: ({ check, id }: { check: boolean; id: string }) =>
      request(`/podcasts/${id}`, { body: { check_feed: check }, method: "PUT" }),
    onSettled: () =>
      Promise.all(["episodes", "saving", "subscriptions"].map((key) => queryClient.invalidateQueries({ queryKey: [key] }))),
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
      void queryClient.invalidateQueries({ queryKey: ["episodes", "search"] });
      return refreshSubscriptions();
    },
  });
}

export function useResubscribe() {
  return useMutation({
    mutationFn: (id: string) => request<TPodcast>(`/subscriptions/${id}`, { method: "POST" }),
    onSuccess: () => Promise.all([refreshSubscriptions(), queryClient.invalidateQueries({ queryKey: ["episodes"] })]),
  });
}

function refreshSubscriptions() {
  return queryClient.invalidateQueries({ exact: true, queryKey: ["subscriptions"] });
}

function isSyncing(podcast: TPodcast) {
  return !podcast.last_sync_at && !podcast.last_sync_error && podcast.check_feed !== false;
}
