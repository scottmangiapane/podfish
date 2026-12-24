import { formatBytes, formatDate, formatDuration, formatTime } from "@/format";

afterEach(() => jest.useRealTimers());

test("times and durations", () => {
  expect([0, 187, 3729].map(formatTime)).toEqual(["0:00", "3:07", "1:02:09"]);
  expect([10, 2880, 3600, 4080].map(formatDuration)).toEqual(["1 min", "48 min", "1 hr", "1 hr 8 min"]);
});

test("sizes", () => {
  expect([850_000, 48e6, 1.2e9].map(formatBytes)).toEqual(["850 KB", "48 MB", "1.2 GB"]);
});

test("recent dates have names", () => {
  jest.useFakeTimers({ now: new Date(2026, 0, 10, 12) });
  const dates = [new Date(2026, 0, 10, 1), new Date(2026, 0, 9, 23), new Date(2025, 5, 1)];
  const [today, yesterday, older] = dates.map((date) => formatDate(date.toISOString()));
  expect([today, yesterday]).toEqual(["Today", "Yesterday"]);
  expect(older).toContain("2025");
});
