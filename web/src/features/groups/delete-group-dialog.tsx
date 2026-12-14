import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { useDeleteGroup } from "~/features/groups/use-delete-group";

export function DeleteGroupDialog() {
  const deletion = useDeleteGroup();
  const name = deletion.group?.name ?? "group";

  return (
    <AlertDialog.Root
      open={deletion.group !== null}
      onOpenChange={(open) => {
        if (!open) deletion.cancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {name}?</AlertDialogTitle>
          <AlertDialogDescription>
            The group chat is removed. The bots stay, with their own chats and memory.
          </AlertDialogDescription>
          {deletion.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {deletion.error}
            </p>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button variant="destructive" disabled={deletion.deleting} onClick={deletion.confirm}>
            Delete
          </Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
