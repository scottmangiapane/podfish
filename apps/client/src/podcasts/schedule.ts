const DAY_MS = 24 * 60 * 60 * 1000;
const MAX_DAYS = 12; // Older episodes may be from before a schedule changed.
const MIN_DAYS = 8;
const WEEKDAYS = ["Sundays", "Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays"];

const RATES = [
  { from: 3, label: "about twice a week", to: 4.5 },
  { from: 5.5, label: "about once a week", to: 9 },
  { from: 12, label: "about every two weeks", to: 16 },
  { from: 26, label: "about once a month", to: 35 },
];

/** When new episodes usually come out, like "on Tuesdays and Fridays". Podcasts rarely say, so this goes by when the
 * latest ones did. It's empty if there isn't a clear pattern, since a wrong guess is worse than none. */
export function describeSchedule(publishedAt: (string | null)[]) {
  const days = latestDays(publishedAt);
  if (days.length < MIN_DAYS) return "";
  const gaps = days.slice(1).map((day, index) => days[index] - day);
  const averageGap = (days[0] - days[days.length - 1]) / gaps.length;
  if (toDay(new Date()) - days[0] > Math.max(14, averageGap * 3)) return ""; // It's on a break, or has ended.
  return describeWeekdays(days) || describeRate(gaps, averageGap);
}

function describeWeekdays(days: number[]) {
  const oldest = days[days.length - 1];
  const allDays = Array.from({ length: days[0] - oldest + 1 }, (_, index) => oldest + index);
  const counts = countWeekdays(days);
  const possible = countWeekdays(allDays);
  const usual = [1, 2, 3, 4, 5, 6, 0].filter((weekday) => counts[weekday] > 0 && counts[weekday] >= possible[weekday] * 0.75);
  const usualCount = usual.reduce((sum, weekday) => sum + counts[weekday], 0);
  if (usualCount < days.length * 0.75) return "";
  if (usual.length === 7) return "every day";
  if (usual.join() === "1,2,3,4,5") return "every weekday";
  if (usual.length > 3) return "most days";
  const names = usual.map((weekday) => WEEKDAYS[weekday]);
  return `on ${names.length === 3 ? `${names[0]}, ${names[1]}, and ${names[2]}` : names.join(" and ")}`;
}

function describeRate(gaps: number[], averageGap: number) {
  const similar = gaps.filter((gap) => gap >= averageGap * 0.5 && gap <= averageGap * 1.5);
  if (similar.length < gaps.length * 0.66) return "";
  return RATES.find(({ from, to }) => averageGap >= from && averageGap <= to)?.label ?? "";
}

/** The latest days that had episodes, newest first. Some podcasts publish several at once. */
function latestDays(publishedAt: (string | null)[]) {
  const dates = publishedAt.filter((iso) => iso !== null).map((iso) => new Date(iso));
  const known = dates.filter((date) => date.getFullYear() > 1970); // The server uses 1970 for unknown dates.
  return [...new Set(known.map(toDay))].sort((a, b) => b - a).slice(0, MAX_DAYS);
}

/** Counts days in the local time zone, so that they match the dates on episodes. */
function toDay(date: Date) {
  return Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / DAY_MS;
}

function countWeekdays(days: number[]) {
  const weekdays = days.map((day) => new Date(day * DAY_MS).getUTCDay());
  return WEEKDAYS.map((_, weekday) => weekdays.filter((other) => other === weekday).length);
}
