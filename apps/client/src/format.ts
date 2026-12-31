const MINUTE = 60;
const HOUR = 60 * MINUTE;

/** 3:07 or 1:02:09 */
export function formatTime(seconds: number) {
  const total = Math.max(0, Math.floor(seconds));
  const h = Math.floor(total / HOUR);
  const m = Math.floor((total % HOUR) / MINUTE);
  const s = String(total % MINUTE).padStart(2, "0");
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${s}` : `${m}:${s}`;
}

/** 48 min or 1 hr 8 min */
export function formatDuration(seconds: number) {
  const minutes = Math.max(1, Math.round(seconds / MINUTE));
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return [h > 0 && `${h} hr`, m > 0 && `${m} min`].filter(Boolean).join(" ");
}

export function formatDate(iso: string) {
  const date = new Date(iso);
  if (date.getFullYear() <= 1970) return ""; // The server uses this for unknown dates.
  const now = new Date();
  if (date.toDateString() === now.toDateString()) return "Today";
  if (date.toDateString() === new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1).toDateString()) return "Yesterday";
  const year = date.getFullYear() === now.getFullYear() ? undefined : "numeric";
  return date.toLocaleDateString(undefined, { day: "numeric", month: "short", year });
}

/** Like formatDate, but with the weekday for the past week. */
export function formatDay(iso: string) {
  const label = formatDate(iso);
  if (label === "Today" || label === "Yesterday") return label;
  const date = new Date(iso);
  const now = new Date();
  const weekAgo = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 6);
  return date >= weekAgo && date < now ? date.toLocaleDateString(undefined, { weekday: "long" }) : label;
}

/** 1 episode or 3 episodes */
export function formatCount(count: number, one: string, many = `${one}s`) {
  return `${count} ${count === 1 ? one : many}`;
}

/** 850 KB, 48 MB, or 1.2 GB */
export function formatBytes(bytes: number) {
  if (bytes < 1e6) return `${Math.round(bytes / 1e3)} KB`;
  return bytes < 1e9 ? `${Math.round(bytes / 1e6)} MB` : `${(bytes / 1e9).toFixed(1)} GB`;
}
