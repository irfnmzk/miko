import type { Computer } from "~/api/types";
import { ComputerBuiltIn, ComputerDevice } from "~/api/types";

export function computerAddress(computer: Computer): string {
  if (computer.kind === ComputerBuiltIn) return "Runs next to miko";
  if (computer.kind === ComputerDevice) return "A desktop app, while it's open";
  const port = computer.port === 22 ? "" : `:${computer.port}`;
  return `${computer.user}@${computer.host}${port} · ${runtimeLabel(computer.runtime)}`;
}

export function runtimeLabel(runtime: string): string {
  return runtime === "podman" ? "Podman" : "Docker";
}

export function botNamesOn(computer: Computer, names: Map<string, string>): string {
  const listed = computer.botIds
    .map((botId) => names.get(botId))
    .filter((name): name is string => name !== undefined);
  if (listed.length === 0) return "No bots";
  return listed.join(", ");
}

export interface ThisDeviceStatus {
  name: string;
  on: boolean;
  connected: boolean;
  runtimeChecked: boolean;
  runtimeProblem: string;
}

export function canTurnOnThisDevice(status: ThisDeviceStatus): boolean {
  return status.runtimeChecked && status.runtimeProblem === "";
}

export function thisDeviceNote(status: ThisDeviceStatus): string {
  if (status.on) {
    if (status.connected) return `Connected. Bots on ${status.name} work while this app is open.`;
    return "Connecting…";
  }
  if (!status.runtimeChecked) return "Checking for Docker or Podman on this device…";
  if (status.runtimeProblem !== "") {
    return `${status.runtimeProblem} Install Docker or Podman here to lend this device to your bots.`;
  }
  return `Bots can work on ${status.name} while this app is open.`;
}
