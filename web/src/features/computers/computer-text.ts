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

export function thisDeviceNote(name: string, on: boolean, connected: boolean): string {
  if (!on) return `Bots can work on ${name} while this app is open. Needs Docker or Podman here.`;
  if (connected) return `Connected. Bots on ${name} work while this app is open.`;
  return "Connecting…";
}
