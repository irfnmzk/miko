const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

export function shortAgo(timestamp: string, now: number): string {
  const elapsed = now - Date.parse(timestamp);
  if (timestamp === "" || Number.isNaN(elapsed)) return "";
  if (elapsed < minute) return "now";
  if (elapsed < hour) return `${Math.floor(elapsed / minute)}m`;
  if (elapsed < day) return `${Math.floor(elapsed / hour)}h`;
  return `${Math.floor(elapsed / day)}d`;
}
