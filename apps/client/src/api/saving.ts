import { useMutation, useQuery } from "@tanstack/react-query";
import { useIsFocused } from "expo-router";

import { queryClient } from "@/api/queryClient";
import { request } from "@/api/request";
import type { TSaveMode, TSaving } from "@/api/types";

/** How often to look for changes while something is being saved. */
export const SAVE_CHECK_MS = 10_000;

export function useSaving() {
  return useQuery({
    queryKey: ["saving"],
    queryFn: () => request<TSaving>("/saving"),
    refetchInterval: SAVE_CHECK_MS, // The server can start saving something at any time.
    staleTime: 0,
    subscribed: useIsFocused(), // Tabs stay open in the background, so this reloads it when going back to one.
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

function refreshSaving() {
  return Promise.all(["episodes", "saving", "subscriptions"].map((key) => queryClient.invalidateQueries({ queryKey: [key] })));
}
