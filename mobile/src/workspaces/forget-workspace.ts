import { confirm } from "@/ui/dialog";
import { forgetWorkspace, type Workspace } from "@/workspaces/workspaces-store";

export function confirmForgetWorkspace(workspace: Workspace, name: string): void {
  confirm({
    title: `Remove ${name}?`,
    message: "This phone signs out of it.",
    confirmText: "Remove",
    destructive: true,
    onConfirm: () => void forgetWorkspace(workspace.server),
  });
}
