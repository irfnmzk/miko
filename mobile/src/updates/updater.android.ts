import { NativeModule, requireNativeModule } from "expo";

import type { NativeUpdateStatus, Updater } from "@/updates/updater-types";

type UpdaterEvents = {
  onUpdateStatus: (status: NativeUpdateStatus) => void;
};

declare class UpdaterModule extends NativeModule<UpdaterEvents> {
  canInstall(): boolean;
  openInstallSettings(): void;
  downloadAndInstall(url: string, sha256: string): Promise<void>;
}

const native = requireNativeModule<UpdaterModule>("MikoUpdater");

export const updater: Updater = {
  supported: true,
  canInstall: () => native.canInstall(),
  openInstallSettings: () => native.openInstallSettings(),
  downloadAndInstall: (url, sha256) => native.downloadAndInstall(url, sha256),
  onStatus: (listener) => {
    const subscription = native.addListener("onUpdateStatus", listener);
    return () => subscription.remove();
  },
};
