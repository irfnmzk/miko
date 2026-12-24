import type { Updater } from "@/updates/updater-types";

export const updater: Updater = {
  supported: false,
  canInstall: () => false,
  openInstallSettings: () => undefined,
  downloadAndInstall: () => Promise.reject(new Error("Updates install only on Android.")),
  onStatus: () => () => undefined,
};
