import { create } from "zustand";

export type UpdatedBy = "app" | "system";

export interface AvailableUpdate {
  version: string;
  page: string;
  download: string | null;
  updatedBy: UpdatedBy | null;
  updating: boolean;
  problem: string | null;
}

export interface DeviceState {
  mode: string;
  server: string;
  servers: string[];
  appVersion: string | null;
  update: AvailableUpdate | null;
  pcs: string[];
}

interface DeviceStore {
  device: DeviceState | null;
}

export const useDeviceStore = create<DeviceStore>(() => ({
  device: null,
}));

export function replaceDeviceState(device: DeviceState) {
  useDeviceStore.setState({ device });
}

export function isServerMode(device: DeviceState | null): boolean {
  return device !== null && device.mode === "server";
}

export function servesThisServer(device: DeviceState | null): boolean {
  return device !== null && device.mode === "server" && device.pcs.includes(device.server);
}

export function isLocalMode(device: DeviceState | null): boolean {
  return device !== null && device.mode === "local";
}
