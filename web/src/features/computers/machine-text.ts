import type { Machine } from "~/api/types";
import { MachineCloud, MachineLocal } from "~/api/types";

export const cloudMachineId = "cloud";

export function isCloud(machine: Machine | undefined): boolean {
  return machine?.kind === MachineCloud;
}

export function runtimeLabel(runtime: string): string {
  return runtime === "podman" ? "Podman" : "Docker";
}

export function machineAddress(machine: Machine): string {
  if (isCloud(machine)) return "Each computer gets its own Kiro sandbox";
  if (machine.kind === MachineLocal) return `This machine · ${runtimeLabel(machine.runtime)}`;
  const port = machine.port === 22 ? "" : `:${machine.port}`;
  return `Machine over SSH · ${machine.user}@${machine.host}${port} · ${runtimeLabel(machine.runtime)}`;
}

function gigabytes(memoryMb: number): string {
  return `${Number((memoryMb / 1024).toFixed(1))} GB`;
}

export function limitsText(cpus: number, memoryMb: number): string {
  const parts: string[] = [];
  if (cpus > 0) parts.push(`${cpus} CPU`);
  if (memoryMb > 0) parts.push(gigabytes(memoryMb));
  return parts.length === 0 ? "No limits" : parts.join(" · ");
}

export function capacityText(machine: Machine): string {
  if (machine.cpus === 0) return "size not checked yet";
  const memory = `${gigabytes(machine.assignedMemoryMb)} of ${gigabytes(machine.memoryMb)}`;
  return `${machine.assignedCpus} of ${machine.cpus} CPUs · ${memory} in use`;
}

export function isOverAssigned(machine: Machine): boolean {
  if (machine.cpus === 0) return false;
  return machine.assignedCpus > machine.cpus || machine.assignedMemoryMb > machine.memoryMb;
}

export const machineSearchFrom = 10;

export function filterMachines(machines: Machine[], query: string): Machine[] {
  const wanted = query.trim().toLowerCase();
  if (wanted === "") return machines;
  return machines.filter(
    (machine) =>
      machine.name.toLowerCase().includes(wanted) || machine.host.toLowerCase().includes(wanted),
  );
}

export function freeText(machine: Machine): string {
  if (machine.cpus === 0) return "";
  return `${machine.roomCpus} CPU · ${gigabytes(machine.roomMemoryMb)} free`;
}

export function roomText(machine: Machine | undefined, extraCpus = 0, extraMemoryMb = 0): string {
  if (machine === undefined) return "";
  if (isCloud(machine)) return "This computer gets its own Kiro sandbox.";
  if (machine.cpus === 0) return `miko hasn't checked ${machine.name}'s size yet.`;
  const cpus = Math.round((machine.roomCpus + extraCpus) * 10) / 10;
  const memory = gigabytes(machine.roomMemoryMb + extraMemoryMb);
  return `Up to ${cpus} CPU · ${memory} on ${machine.name} (computers can use 80% of a machine).`;
}
