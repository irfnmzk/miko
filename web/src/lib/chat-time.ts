const dayMilliseconds = 24 * 60 * 60 * 1000;

function startOfDay(moment: Date): number {
  return new Date(moment.getFullYear(), moment.getMonth(), moment.getDate()).getTime();
}

export function chatTime(timestamp: string, now: Date = new Date()): string {
  const moment = new Date(timestamp);
  if (timestamp === "" || Number.isNaN(moment.getTime())) return "";
  const daysAgo = Math.round((startOfDay(now) - startOfDay(moment)) / dayMilliseconds);
  if (daysAgo <= 0) {
    return moment.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
  }
  if (daysAgo === 1) return "Yesterday";
  if (daysAgo < 7) return moment.toLocaleDateString(undefined, { weekday: "short" });
  return moment.toLocaleDateString(undefined, { day: "numeric", month: "short" });
}

function validMoment(timestamp: string): Date | null {
  const moment = new Date(timestamp);
  if (timestamp === "" || Number.isNaN(moment.getTime())) return null;
  return moment;
}

export function messageClock(timestamp: string): string {
  const moment = validMoment(timestamp);
  if (moment === null) return "";
  return moment.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
}

export function dayKey(timestamp: string): string {
  const moment = validMoment(timestamp);
  if (moment === null) return "";
  return `${moment.getFullYear()}-${moment.getMonth() + 1}-${moment.getDate()}`;
}

export function dayLabel(timestamp: string, now: Date = new Date()): string {
  const moment = validMoment(timestamp);
  if (moment === null) return "";
  const daysAgo = Math.round((startOfDay(now) - startOfDay(moment)) / dayMilliseconds);
  if (daysAgo <= 0) return "Today";
  if (daysAgo === 1) return "Yesterday";
  if (daysAgo < 7) return moment.toLocaleDateString(undefined, { weekday: "long" });
  if (moment.getFullYear() === now.getFullYear()) {
    return moment.toLocaleDateString(undefined, { day: "numeric", month: "short" });
  }
  return moment.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
}
