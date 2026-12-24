export type NativeUpdateStatus =
  | { phase: "downloading"; progress: number }
  | { phase: "installing" }
  | { phase: "installed" }
  | { phase: "cancelled" }
  | { phase: "failed"; message: string };

export interface Updater {
  supported: boolean;
  canInstall: () => boolean;
  openInstallSettings: () => void;
  downloadAndInstall: (url: string, sha256: string) => Promise<void>;
  onStatus: (listener: (status: NativeUpdateStatus) => void) => () => void;
}
