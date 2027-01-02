import { describeError } from "@/api/connection";
import { confirm } from "@/ui/dialog";
import { startForgetWorkspace, type Workspace } from "@/workspaces/workspaces-store";

function retryForgetWorkspace(remove: () => Promise<void>, name: string): void {
  void remove().catch((failure) => {
    confirm({
      title: `Couldn't remove ${name}`,
      message: `${describeError(failure, "Couldn't remove this workspace.")} Your sign-in is still on this phone.`,
      confirmText: "Retry",
      destructive: true,
      onConfirm: () => retryForgetWorkspace(remove, name),
    });
  });
}

export function confirmForgetWorkspace(workspace: Workspace, name: string): void {
  confirm({
    title: `Remove ${name}?`,
    message: "This phone signs out of it.",
    confirmText: "Remove",
    destructive: true,
    onConfirm: () => retryForgetWorkspace(startForgetWorkspace(workspace.server), name),
  });
}
