const dayMilliseconds = 24 * 60 * 60 * 1000;

const clockFormat = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" });
const shortWeekdayFormat = new Intl.DateTimeFormat(undefined, { weekday: "short" });
const longWeekdayFormat = new Intl.DateTimeFormat(undefined, { weekday: "long" });
const dayMonthFormat = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });
const dayMonthYearFormat = new Intl.DateTimeFormat(undefined, {
  day: "numeric",
  month: "short",
  year: "numeric",
});

function startOfDay(moment: Date): number {
  return new Date(moment.getFullYear(), moment.getMonth(), moment.getDate()).getTime();
}

export function chatTime(timestamp: string, now: Date = new Date()): string {
  const moment = new Date(timestamp);
  if (timestamp === "" || Number.isNaN(moment.getTime())) return "";
  const daysAgo = Math.round((startOfDay(now) - startOfDay(moment)) / dayMilliseconds);
  if (daysAgo <= 0) {
    return clockFormat.format(moment);
  }
  if (daysAgo === 1) return "Yesterday";
  if (daysAgo < 7) return shortWeekdayFormat.format(moment);
  return dayMonthFormat.format(moment);
}

function validMoment(timestamp: string): Date | null {
  const moment = new Date(timestamp);
  if (timestamp === "" || Number.isNaN(moment.getTime())) return null;
  return moment;
}

export function messageClock(timestamp: string): string {
  const moment = validMoment(timestamp);
  if (moment === null) return "";
  return clockFormat.format(moment);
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
  if (daysAgo < 7) return longWeekdayFormat.format(moment);
  if (moment.getFullYear() === now.getFullYear()) return dayMonthFormat.format(moment);
  return dayMonthYearFormat.format(moment);
}
