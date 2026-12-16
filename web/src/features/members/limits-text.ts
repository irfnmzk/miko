import type { MemberLimits, MemberUsage } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import { formatCredits } from "~/features/providers/usage-text";

export const unlimitedText = "Unlimited";
export const noLimitText = "No limit";

function gigabytes(memoryMb: number): string {
  return `${Number((memoryMb / 1024).toFixed(1))} GB`;
}

export function creditsText(usage: MemberUsage, limits: MemberLimits): string {
  const used = formatCredits(usage.credits);
  if (limits.unlimited) return `${used} · ${unlimitedText}`;
  if (limits.credits === 0) return `${used} · ${noLimitText}`;
  return `${used} of ${formatCredits(limits.credits)}`;
}

export function countText(used: number, limit: number, unlimited: boolean): string {
  if (unlimited) return `${used} · ${unlimitedText}`;
  return `${used} of ${limit}`;
}

export function memoryText(usedMb: number, limitMb: number, unlimited: boolean): string {
  if (unlimited) return `${gigabytes(usedMb)} · ${unlimitedText}`;
  return `${gigabytes(usedMb)} of ${gigabytes(limitMb)}`;
}

export function resetText(creditsResets: string): string {
  const day = new Date(creditsResets);
  if (Number.isNaN(day.getTime())) return "";
  const shown = day.toLocaleDateString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  return `Credits reset on ${shown}.`;
}

export function roleText(role: string): string {
  return role === MemberRoleOwner ? "Owner" : "Member";
}

export interface UsageLine {
  label: string;
  value: string;
}

export function usageLines(usage: MemberUsage, limits: MemberLimits): UsageLine[] {
  const unlimited = limits.unlimited;
  return [
    { label: "Credits", value: creditsText(usage, limits) },
    { label: "Bots", value: countText(usage.bots, limits.bots, unlimited) },
    { label: "Computers", value: countText(usage.computers, limits.computers, unlimited) },
    { label: "CPUs", value: countText(usage.cpus, limits.cpus, unlimited) },
    { label: "Memory", value: memoryText(usage.memoryMb, limits.memoryMb, unlimited) },
  ];
}
