const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;
const week = 7 * day;

export function formatCompactRelativeTime(timestamp: string, nowMs: number): string {
  const elapsed = nowMs - Date.parse(timestamp);
  if (Number.isNaN(elapsed)) return "";
  if (elapsed < minute) return "now";
  if (elapsed < hour) return `${Math.floor(elapsed / minute)}m`;
  if (elapsed < day) return `${Math.floor(elapsed / hour)}h`;
  if (elapsed < week) return `${Math.floor(elapsed / day)}d`;
  return `${Math.floor(elapsed / week)}w`;
}
