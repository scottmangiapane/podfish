const MINUTE = 60;
const HOUR = 60 * MINUTE;
const DAY_MS = 24 * HOUR * 1000;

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
  const now = new Date();
  if (date.toDateString() === now.toDateString()) return "Today";
  if (date.toDateString() === new Date(now.getTime() - DAY_MS).toDateString()) return "Yesterday";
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

const ENTITIES: Record<string, string> = { "&amp;": "&", "&gt;": ">", "&lt;": "<", "&nbsp;": " ", "&quot;": '"' };

/** Descriptions are HTML, but only their text is shown. */
export function plainText(html: string) {
  return html
    .replace(/<li>/gi, "• ")
    .replace(/<br\s*\/?>|<\/(li|ol|p|ul)>/gi, "\n")
    .replace(/<[^>]*>/g, "")
    .replace(/&#(\d+);/g, (_, code) => String.fromCodePoint(Number(code)))
    .replace(/&(amp|gt|lt|nbsp|quot);/g, (entity) => ENTITIES[entity])
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}
