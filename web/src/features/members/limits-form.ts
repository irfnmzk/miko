import type { MemberLimits, UpdateMemberLimitsRequest } from "~/api/types";

export interface LimitsForm {
  spend: Record<string, string>;
  bots: string;
  cpus: string;
  memoryGb: string;
  computers: string;
  storageGb: string;
}

function gigabytesOf(megabytes: number): string {
  return String(Number((megabytes / 1024).toFixed(1)));
}

export function limitsFormOf(limits: MemberLimits): LimitsForm {
  const spend: Record<string, string> = {};
  for (const [harnessId, limit] of Object.entries(limits.spend)) spend[harnessId] = String(limit);
  return {
    spend,
    bots: String(limits.bots),
    cpus: String(limits.cpus),
    memoryGb: gigabytesOf(limits.memoryMb),
    computers: String(limits.computers),
    storageGb: gigabytesOf(limits.storageMb),
  };
}

export function spendField(form: LimitsForm, harnessId: string): string {
  return form.spend[harnessId] ?? "0";
}

function amount(text: string): number | null {
  const trimmed = text.trim();
  if (trimmed === "") return null;
  const value = Number(trimmed);
  return Number.isFinite(value) && value >= 0 ? value : null;
}

function wholeAmount(text: string): number | null {
  const value = amount(text);
  return value !== null && Number.isInteger(value) ? value : null;
}

function spendAmounts(spend: Record<string, string>): Record<string, number> | null {
  const amounts: Record<string, number> = {};
  for (const [harnessId, text] of Object.entries(spend)) {
    const value = amount(text);
    if (value === null) return null;
    amounts[harnessId] = value;
  }
  return amounts;
}

export function limitsRequest(form: LimitsForm): UpdateMemberLimitsRequest | null {
  const spend = spendAmounts(form.spend);
  const bots = wholeAmount(form.bots);
  const cpus = amount(form.cpus);
  const memoryGb = amount(form.memoryGb);
  const computers = wholeAmount(form.computers);
  const storageGb = amount(form.storageGb);
  if (spend === null) return null;
  if (bots === null || cpus === null || memoryGb === null) return null;
  if (computers === null || storageGb === null) return null;
  return {
    spend,
    bots,
    cpus,
    memoryMb: Math.round(memoryGb * 1024),
    computers,
    storageMb: Math.round(storageGb * 1024),
  };
}
