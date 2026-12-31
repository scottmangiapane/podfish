import { formatDay } from "@/format";

/** Splits a sorted list into days, for showing under headings. */
export function splitByDay<T>(items: T[], getDate: (item: T) => string) {
  const days: { data: T[]; title: string }[] = [];
  for (const item of items) {
    const title = formatDay(getDate(item));
    if (days.at(-1)?.title !== title) days.push({ data: [], title });
    days[days.length - 1].data.push(item);
  }
  return days;
}
