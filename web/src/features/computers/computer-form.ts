export interface SizeForm {
  cpus: string;
  memoryGb: string;
}

export const defaultSize: SizeForm = { cpus: "2", memoryGb: "4" };

const namePattern = /^[a-z0-9][a-z0-9-]{0,39}$/;

export function isComputerName(name: string): boolean {
  return namePattern.test(name.trim());
}

export function sizeNumbers(form: SizeForm): { cpus: number; memoryMb: number } | null {
  const cpus = Number(form.cpus.trim());
  const memoryGb = Number(form.memoryGb.trim());
  if (!Number.isFinite(cpus) || !Number.isFinite(memoryGb) || cpus <= 0 || memoryGb <= 0) {
    return null;
  }
  return { cpus, memoryMb: Math.round(memoryGb * 1024) };
}

export function sizeFormOf(cpus: number, memoryMb: number): SizeForm {
  return { cpus: String(cpus), memoryGb: String(Number((memoryMb / 1024).toFixed(1))) };
}
