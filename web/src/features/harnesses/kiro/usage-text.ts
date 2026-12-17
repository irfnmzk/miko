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

export function spendShare(credits: number, largest: number): string {
  if (largest <= 0) return "0%";
  return `${Math.round((credits / largest) * 100)}%`;
}

export function usedOfIncluded(used: number, included: number): string {
  if (included === 0) return "Not checked yet";
  return `${formatCredits(used)} / ${formatCredits(included)}`;
}
