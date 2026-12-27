import { useMutation, useQuery } from "@tanstack/react-query";

import { queryClient } from "@/api/queryClient";
import { request } from "@/api/request";
import type { TDevice, TInvite, TUser } from "@/api/types";

/** Whether the server is new and has no accounts yet. */
export function useNeedsSetup(enabled: boolean) {
  return useQuery({
    enabled,
    queryKey: ["setup"],
    queryFn: () => request<{ needs_setup: boolean }>("/auth/setup"),
    staleTime: 0,
  }).data?.needs_setup ?? false;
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

export function useInvites() {
  return useQuery({ queryKey: ["invites"], queryFn: () => request<TInvite[]>("/invites") });
}

export function useCancelInvite() {
  return useMutation({
    mutationFn: (id: string) => request(`/invites/${id}`, { method: "DELETE" }),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["invites"] }),
  });
}

/** Makes a password reset link for a user, or an invite if there isn't one. */
export function useCreateLink() {
  return useMutation({
    mutationFn: async (user: TUser | null) => {
      const path = user ? `/users/${user.user_id}/reset-link` : "/invites";
      const { url } = await request<{ url: string }>(path, { method: "POST" });
      return { url, user };
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["invites"] }),
  });
}
