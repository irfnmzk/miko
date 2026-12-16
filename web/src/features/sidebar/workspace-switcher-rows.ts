import { thisComputerTarget } from "~/features/desktop/desktop-bridge";
import type { DeviceState } from "~/state/device-store";

export interface SwitcherRow {
  target: string;
  title: string;
  subtitle: string;
}

export function serverHost(origin: string): string {
  try {
    return new URL(origin).host;
  } catch {
    return origin;
  }
}

export function switcherRows(device: DeviceState | null): SwitcherRow[] {
  const here = { target: thisComputerTarget, title: "This computer", subtitle: "kiro runs here" };
  const servers = (device?.servers ?? []).map((origin) => {
    const host = serverHost(origin);
    return { target: origin, title: host, subtitle: `kiro runs on ${host}` };
  });
  return [here, ...servers];
}

export function currentTarget(device: DeviceState | null): string {
  if (device === null) return "";
  if (device.mode === "local") return thisComputerTarget;
  if (device.mode === "server") return device.server;
  return "";
}

export function workspaceTitle(workspaceName: string | undefined): string {
  return workspaceName === undefined || workspaceName === "" ? "miko" : workspaceName;
}
