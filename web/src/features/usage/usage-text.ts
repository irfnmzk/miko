import type { Usage } from "~/api/types";

const creditFormat = new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 });

export function formatCredits(credits: number): string {
  return creditFormat.format(credits);
}

export function creditsLeft(usage: Usage): number {
  return Math.max(usage.included - usage.used, 0);
}

export function formatResetDay(resetsOn: string): string {
  const day = new Date(`${resetsOn}T00:00:00`);
  if (Number.isNaN(day.getTime())) return resetsOn;
  return day.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
}

export function leftLine(usage: Usage): string {
  const left = `${formatCredits(creditsLeft(usage))} left`;
  if (usage.resetsOn === "") return left;
  return `${left} · resets on ${formatResetDay(usage.resetsOn)}`;
}

export function isRunningLow(usage: Usage): boolean {
  return usage.percent >= 90;
}

export function filledWidth(usage: Usage): string {
  return `${Math.min(Math.max(usage.percent, 0), 100)}%`;
}

export function checkedLine(checkedAt: string): string {
  const moment = new Date(checkedAt);
  if (Number.isNaN(moment.getTime())) return "";
  return `Checked at ${moment.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" })}`;
}

export function spendShare(credits: number, largest: number): string {
  if (largest <= 0) return "0%";
  return `${Math.round((credits / largest) * 100)}%`;
}

export function countingNote(usage: Usage): string {
  const since = usage.since === "" ? "this billing month" : `since ${formatResetDay(usage.since)}`;
  if (usage.counting === "" || usage.counting <= usage.since) return `Credits used ${since}.`;
  return `miko started counting on ${formatResetDay(usage.counting)}, so earlier credits aren't split by bot.`;
}
