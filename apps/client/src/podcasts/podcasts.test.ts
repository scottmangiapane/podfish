import type { TPodcast } from "@/api/types";
import { filterPodcasts, isOutdated } from "@/podcasts/podcasts";

const podcasts = [
  { author: "Ana Muñoz", title: "Café Stories" },
  { author: "Someone Else", title: "History Daily" },
] as TPodcast[];

function find(search: string) {
  return filterPodcasts(podcasts, search).map(({ title }) => title);
}

test("ignores accents, capitals, and the order of words", () => {
  expect(find("cafe")).toEqual(["Café Stories"]);
  expect(find("MUNOZ stor")).toEqual(["Café Stories"]);
  expect(find("daily history")).toEqual(["History Daily"]);
  expect(find("cafe daily")).toEqual([]);
  expect(find("  ")).toHaveLength(2);
});

test("only mentions failures that last", () => {
  const hoursAgo = (hours: number) => new Date(Date.now() - hours * 60 * 60 * 1000).toISOString();
  expect(isOutdated({ last_sync_at: hoursAgo(48), last_sync_error: "" })).toBe(false);
  expect(isOutdated({ last_sync_at: hoursAgo(3), last_sync_error: "Unable to reach that feed" })).toBe(false);
  expect(isOutdated({ last_sync_at: hoursAgo(25), last_sync_error: "Unable to reach that feed" })).toBe(true);
  expect(isOutdated({ last_sync_at: null, last_sync_error: "Unable to reach that feed" })).toBe(true);
});
