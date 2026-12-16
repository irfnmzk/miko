import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { useRemoveMember } from "~/features/members/use-remove-member";

export function RemoveMemberDialog() {
  const removal = useRemoveMember();
  const name = removal.member?.name ?? "this member";

  return (
    <AlertDialog.Root
      open={removal.member !== null}
      onOpenChange={(open) => {
        if (!open) removal.cancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {name}?</AlertDialogTitle>
          <AlertDialogDescription>
            Their connections are deleted. Their bots and computers are archived. They are signed
            out.
          </AlertDialogDescription>
          {removal.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {removal.error}
            </p>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button variant="destructive" disabled={removal.removing} onClick={removal.confirm}>
            Remove
          </Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
