import type { HarnessCatalog, MemberLimits, MemberUsage } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";
import { formatDollars } from "~/features/harnesses/miko/model-filter";
import { formatBytes, formatMegabytes } from "~/lib/byte-size";

export const unlimitedText = "Unlimited";
export const noLimitText = "No limit";

function gigabytes(memoryMb: number): string {
  return `${Number((memoryMb / 1024).toFixed(1))} GB`;
}

export type SpendHarness = Pick<HarnessCatalog, "id" | "name" | "costUnit">;

const dollarUnit = "usd";

export function formatSpend(unit: string, amount: number): string {
  return unit === dollarUnit ? formatDollars(amount) : formatCredits(amount);
}

export function unitWord(unit: string): string {
  return unit === dollarUnit ? "dollars" : "credits";
}

function amountText(unit: string, amount: number): string {
  const shown = formatSpend(unit, amount);
  return unit === dollarUnit ? shown : `${shown} credits`;
}

function spentOn(harness: SpendHarness, usage: MemberUsage): number {
  return usage.spent[harness.id] ?? 0;
}

function limitOn(harness: SpendHarness, limits: MemberLimits): number {
  return limits.spend[harness.id] ?? 0;
}

export function spendText(harness: SpendHarness, usage: MemberUsage, limits: MemberLimits): string {
  const used = formatSpend(harness.costUnit, spentOn(harness, usage));
  if (limits.unlimited) return `${used} · ${unlimitedText}`;
  const limit = limitOn(harness, limits);
  if (limit === 0) return `${used} · ${noLimitText}`;
  return `${used} of ${formatSpend(harness.costUnit, limit)}`;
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

export function resetText(spendResets: string): string {
  const day = new Date(spendResets);
  if (Number.isNaN(day.getTime())) return "";
  const shown = day.toLocaleDateString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  return `Monthly limits reset on ${shown}.`;
}

export function roleText(role: string): string {
  return role === MemberRoleOwner ? "Owner" : "Member";
}

export type SpendLevel = "fine" | "low" | "out";

export interface SpendLeft {
  text: string;
  level: SpendLevel;
  percent: number;
}

export function spendLeft(
  harness: SpendHarness,
  usage: MemberUsage,
  limits: MemberLimits,
): SpendLeft | null {
  const limit = limitOn(harness, limits);
  if (limits.unlimited || limit <= 0) return null;
  const used = spentOn(harness, usage);
  const left = Math.max(0, limit - used);
  const share = used / limit;
  const percent = Math.min(100, Math.round(share * 100));
  if (left === 0)
    return { text: `${harness.name}: nothing left this month`, level: "out", percent };
  return {
    text: `${harness.name}: ${amountText(harness.costUnit, left)} left this month`,
    level: share >= 0.8 ? "low" : "fine",
    percent,
  };
}

export function tightestSpendLeft(
  harnesses: SpendHarness[],
  usage: MemberUsage,
  limits: MemberLimits,
): SpendLeft | null {
  let tightest: SpendLeft | null = null;
  for (const harness of harnesses) {
    const left = spendLeft(harness, usage, limits);
    if (left !== null && (tightest === null || left.percent > tightest.percent)) tightest = left;
  }
  return tightest;
}

export interface UsageLine {
  label: string;
  value: string;
  spendLeft: SpendLeft | null;
}

function plainLine(label: string, value: string): UsageLine {
  return { label, value, spendLeft: null };
}

export function usageLines(
  harnesses: SpendHarness[],
  usage: MemberUsage,
  limits: MemberLimits,
): UsageLine[] {
  const unlimited = limits.unlimited;
  const spendLines = harnesses.map((harness) => ({
    label: harness.name,
    value: spendText(harness, usage, limits),
    spendLeft: spendLeft(harness, usage, limits),
  }));
  return [
    ...spendLines,
    plainLine("Bots", countText(usage.bots, limits.bots, unlimited)),
    plainLine("Computers", countText(usage.computers, limits.computers, unlimited)),
    plainLine("CPUs", countText(usage.cpus, limits.cpus, unlimited)),
    plainLine("Memory", memoryText(usage.memoryMb, limits.memoryMb, unlimited)),
    plainLine("Storage", storageText(usage.storageBytes, limits.storageMb, unlimited)),
  ];
}
