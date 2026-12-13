import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { useDeleteBot } from "~/features/bots/use-delete-bot";

export function DeleteBotDialog() {
  const deletion = useDeleteBot();
  const name = deletion.bot?.name ?? "bot";

  return (
    <AlertDialog.Root
      open={deletion.bot !== null}
      onOpenChange={(open) => {
        if (!open) deletion.cancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {name}?</AlertDialogTitle>
          <AlertDialogDescription>
            {name} stops working and leaves the sidebar. Its chat and memory stay on disk.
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
