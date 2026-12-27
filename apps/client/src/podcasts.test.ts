import type { TPodcast } from "@/api/types";
import { filterPodcasts } from "@/podcasts";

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
