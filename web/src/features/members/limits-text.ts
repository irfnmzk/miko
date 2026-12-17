import type { MemberLimits, MemberUsage } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";
import { formatBytes, formatMegabytes } from "~/lib/byte-size";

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

export function storageText(usedBytes: number, limitMb: number, unlimited: boolean): string {
  if (unlimited) return `${formatBytes(usedBytes)} · ${unlimitedText}`;
  return `${formatBytes(usedBytes)} of ${formatMegabytes(limitMb)}`;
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
    { label: "Storage", value: storageText(usage.storageBytes, limits.storageMb, unlimited) },
  ];
}

export type CreditLevel = "fine" | "low" | "out";

export interface CreditsLeft {
  text: string;
  level: CreditLevel;
}

export function creditsLeft(usage: MemberUsage, limits: MemberLimits): CreditsLeft | null {
  if (limits.unlimited || limits.credits <= 0) return null;
  const left = Math.max(0, limits.credits - usage.credits);
  const share = usage.credits / limits.credits;
  if (left === 0) return { text: "No credits left this month", level: "out" };
  return {
    text: `${formatCredits(left)} credits left this month`,
    level: share >= 0.8 ? "low" : "fine",
  };
}

export function creditsPercent(usage: MemberUsage, limits: MemberLimits): number | null {
  if (limits.unlimited || limits.credits <= 0) return null;
  return Math.min(100, Math.round((usage.credits / limits.credits) * 100));
}
