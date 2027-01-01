import { describeSchedule } from "@/podcasts/schedule";

const TODAY = new Date(2026, 5, 12, 12); // A Friday.

beforeEach(() => void jest.useFakeTimers({ now: TODAY }));
afterEach(() => jest.useRealTimers());

/** Takes how many days ago each episode came out. */
function describeDaysAgo(daysAgo: number[]) {
  return describeSchedule(daysAgo.map((days) => new Date(2026, 5, 12 - days, 9).toISOString()));
}

function every(days: number, count = 10) {
  return Array.from({ length: count }, (_, index) => index * days);
}

test("podcasts with regular days", () => {
  expect(describeDaysAgo(every(7))).toBe("on Fridays");
  expect(describeDaysAgo([0, 3, 7, 10, 14, 17, 21, 24])).toBe("on Tuesdays and Fridays");
  expect(describeDaysAgo([0, 2, 4, 7, 9, 11, 14, 16, 18])).toBe("on Mondays, Wednesdays, and Fridays");
  expect(describeDaysAgo([0, 1, 2, 3, 4, 7, 8, 9, 10, 11])).toBe("every weekday");
  expect(describeDaysAgo(every(1))).toBe("every day");
  expect(describeDaysAgo(every(1, 12))).toBe("every day"); // Some weekdays only come up once.
});

test("a skipped week or a bonus episode doesn't change the days", () => {
  expect(describeDaysAgo([0, 7, 21, 28, 35, 42, 49, 56, 63])).toBe("on Fridays");
  expect(describeDaysAgo([0, 2, 7, 14, 21, 28, 35, 42, 49])).toBe("on Fridays");
});

test("podcasts without regular days", () => {
  expect(describeDaysAgo([0, 6, 14, 20, 29, 35, 41, 50])).toBe("about once a week");
  expect(describeDaysAgo([0, 2, 7, 9, 14, 17, 21, 24, 28, 30, 35, 38])).toBe("about twice a week");
  expect(describeDaysAgo(every(14))).toBe("about every two weeks");
  expect(describeDaysAgo(every(30))).toBe("about once a month");
});

test("nothing is said without a clear pattern", () => {
  expect(describeDaysAgo([0, 18, 32, 46, 52, 61, 186, 188, 270])).toBe("");
  expect(describeDaysAgo(every(220))).toBe("");
  expect(describeDaysAgo(every(7, 5))).toBe(""); // Too new to tell.
  expect(describeDaysAgo(every(7).map((days) => days + 60))).toBe(""); // No longer publishing.
  expect(describeSchedule([null, "1970-01-01T00:00:03Z"])).toBe("");
});

test("several episodes on the same day count once", () => {
  expect(describeDaysAgo(every(7).flatMap((days) => [days, days, days]))).toBe("on Fridays");
});
