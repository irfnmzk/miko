import { AlertDialog } from "@base-ui/react/alert-dialog";

import type { Project } from "~/api/types";
import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";

function sessionCountLabel(count: number): string {
  return count === 1 ? "1 session" : `${count} sessions`;
}

export function RemoveProjectDialog({
  project,
  onConfirm,
  onCancel,
}: {
  project: Project | null;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  return (
    <AlertDialog.Root
      open={project !== null}
      onOpenChange={(open) => {
        if (!open) onCancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {project?.name ?? "project"}?</AlertDialogTitle>
          <AlertDialogDescription className="whitespace-pre-line">
            {project
              ? `${sessionCountLabel(project.sessionCount)} stay in the sidebar under No project. The folder on disk is not touched.`
              : null}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button variant="destructive" onClick={onConfirm}>
            Remove
          </Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
