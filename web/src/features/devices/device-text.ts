const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

export function lastSeenText(lastSeenAt: string, now: number): string {
  const elapsed = now - Date.parse(lastSeenAt);
  if (Number.isNaN(elapsed)) return "";
  if (elapsed < 2 * hour) return "Active now";
  if (elapsed < 2 * day) return `Active ${Math.floor(elapsed / hour)} hours ago`;
  return `Active ${Math.floor(elapsed / day)} days ago`;
}
