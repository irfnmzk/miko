import type { MemberLimits, UpdateMemberLimitsRequest } from "~/api/types";

export interface LimitsForm {
  credits: string;
  dollars: string;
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
  return {
    credits: String(limits.credits),
    dollars: String(limits.dollars),
    bots: String(limits.bots),
    cpus: String(limits.cpus),
    memoryGb: gigabytesOf(limits.memoryMb),
    computers: String(limits.computers),
    storageGb: gigabytesOf(limits.storageMb),
  };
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

export function limitsRequest(form: LimitsForm): UpdateMemberLimitsRequest | null {
  const credits = amount(form.credits);
  const dollars = amount(form.dollars);
  const bots = wholeAmount(form.bots);
  const cpus = amount(form.cpus);
  const memoryGb = amount(form.memoryGb);
  const computers = wholeAmount(form.computers);
  const storageGb = amount(form.storageGb);
  if (credits === null || dollars === null) return null;
  if (bots === null || cpus === null || memoryGb === null) return null;
  if (computers === null || storageGb === null) return null;
  return {
    credits,
    dollars,
    bots,
    cpus,
    memoryMb: Math.round(memoryGb * 1024),
    computers,
    storageMb: Math.round(storageGb * 1024),
  };
}
