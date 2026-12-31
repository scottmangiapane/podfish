import { useRouter } from "expo-router";

import { useAddPodcast } from "@/api/podcasts";

/** Subscribes to a podcast by its RSS link, then opens its page instead of the current one. */
export function useSubscribe() {
  const router = useRouter();
  const { error, isPending, mutate } = useAddPodcast();

  function subscribe(rss: string) {
    mutate(rss, {
      onSuccess: ({ podcast_id }) => router.replace({ pathname: "/podcasts/[id]", params: { id: podcast_id } }),
    });
  }

  return { error, isPending, subscribe };
}
