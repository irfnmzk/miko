import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { useDeleteSecret } from "~/features/vault/use-delete-secret";

export function DeleteSecretDialog() {
  const removal = useDeleteSecret();
  const name = removal.secret?.name ?? "this secret";

  return (
    <AlertDialog.Root
      open={removal.secret !== null}
      onOpenChange={(open) => {
        if (!open) removal.cancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {name}?</AlertDialogTitle>
          <AlertDialogDescription>
            Your bots can no longer use it. Its values are gone for good.
          </AlertDialogDescription>
          {removal.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {removal.error}
            </p>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button variant="destructive" disabled={removal.deleting} onClick={removal.confirm}>
            Delete
          </Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
