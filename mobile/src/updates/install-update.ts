import { describeError } from "@/api/connection";
import { updater } from "@/updates/updater";
import type { NativeUpdateStatus } from "@/updates/updater-types";
import { useUpdatesStore } from "@/updates/updates-store";

export async function installUpdate(): Promise<void> {
  const { available, phase } = useUpdatesStore.getState();
  if (available === null || phase === "downloading" || phase === "installing") return;
  if (!updater.canInstall()) {
    useUpdatesStore.setState({ phase: "permission", error: "" });
    updater.openInstallSettings();
    return;
  }
  useUpdatesStore.setState({ phase: "downloading", progress: 0, error: "" });
  try {
    await updater.downloadAndInstall(available.apkUrl, available.sha256);
  } catch (failure) {
    useUpdatesStore.setState({
      phase: "failed",
      error: describeError(failure, "Couldn't update."),
    });
  }
}

export function resumeAfterPermission(): void {
  if (useUpdatesStore.getState().phase !== "permission") return;
  if (!updater.canInstall()) return;
  void installUpdate();
}

export function applyNativeStatus(status: NativeUpdateStatus): void {
  switch (status.phase) {
    case "downloading":
      useUpdatesStore.setState({ phase: "downloading", progress: status.progress });
      return;
    case "installing":
      useUpdatesStore.setState({ phase: "installing" });
      return;
    case "failed":
      useUpdatesStore.setState({ phase: "failed", error: status.message });
      return;
    case "installed":
    case "cancelled":
      useUpdatesStore.setState({ phase: "idle" });
  }
}
