import type { TPodcast } from "@/api/types";
import { deviceLanguages, findSubscribed, isLink } from "@/discover";

test("recognizes links, so that private ones aren't searched for", () => {
  for (const link of ["https://example.com/feed", " http://a.b ", "https:", "example.com/feed?key=1", "feed://example.com/a", "HTTPS://A.B/c"]) {
    expect([link, isLink(link)]).toEqual([link, true]);
  }
  for (const words of ["", "history", "Serial: Season 1", "https is great", "This American Life", "99.9", "and/or", "Mr. Robot / recap"]) {
    expect([words, isLink(words)]).toEqual([words, false]);
  }
});

test("lists the language with and without its region", () => {
  expect(deviceLanguages("en-US")).toBe("en,en-us");
  expect(deviceLanguages("es")).toBe("es");
});

test("finds subscriptions whose links are written differently", () => {
  const podcasts = [{ podcast_id: "1", rss: "https://example.com/Feed/" }] as TPodcast[];
  expect(findSubscribed(podcasts, "http://EXAMPLE.com/Feed")?.podcast_id).toBe("1");
  expect(findSubscribed(podcasts, "https://example.com/feed")).toBeUndefined();
  expect(findSubscribed(undefined, "https://example.com/Feed")).toBeUndefined();
});
