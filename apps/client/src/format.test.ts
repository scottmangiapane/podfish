import { formatBytes, formatCount, formatDate, formatDuration, formatTime } from "@/format";

afterEach(() => jest.useRealTimers());

test("times and durations", () => {
  expect([0, 187, 3729].map(formatTime)).toEqual(["0:00", "3:07", "1:02:09"]);
  expect([10, 2880, 3600, 4080].map(formatDuration)).toEqual(["1 min", "48 min", "1 hr", "1 hr 8 min"]);
});

test("amounts", () => {
  expect([formatCount(1, "episode"), formatCount(0, "episode")]).toEqual(["1 episode", "0 episodes"]);
  expect([formatCount(1, "person", "people"), formatCount(2, "person", "people")]).toEqual(["1 person", "2 people"]);
});

test("sizes", () => {
  expect([850_000, 48e6, 1.2e9].map(formatBytes)).toEqual(["850 KB", "48 MB", "1.2 GB"]);
});

test("unknown dates are left out", () => {
  expect(formatDate("1970-01-01T00:00:03Z")).toBe("");
});

test("recent dates have names", () => {
  jest.useFakeTimers({ now: new Date(2026, 0, 10, 12) });
  const dates = [new Date(2026, 0, 10, 1), new Date(2026, 0, 9, 23), new Date(2025, 5, 1)];
  const [today, yesterday, older] = dates.map((date) => formatDate(date.toISOString()));
  expect([today, yesterday]).toEqual(["Today", "Yesterday"]);
  expect(older).toContain("2025");
});
