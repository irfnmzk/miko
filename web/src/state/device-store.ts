import { create } from "zustand";

export interface DeviceState {
  mode: string;
  server: string;
  name: string;
  hostKey: string;
  computerId: string;
  connected: boolean;
  runtimeChecked: boolean;
  runtimeProblem: string;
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
