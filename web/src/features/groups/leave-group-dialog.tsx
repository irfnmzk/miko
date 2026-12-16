import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { useLeaveGroup } from "~/features/groups/use-leave-group";

export function LeaveGroupDialog() {
  const leaving = useLeaveGroup();
  const name = leaving.group?.name ?? "the group";

  return (
    <AlertDialog.Root
      open={leaving.group !== null}
      onOpenChange={(open) => {
        if (!open) leaving.cancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>Leave {name}?</AlertDialogTitle>
          <AlertDialogDescription>
            Your bots leave with you. The others keep the chat.
          </AlertDialogDescription>
          {leaving.error ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {leaving.error}
            </p>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button variant="destructive" disabled={leaving.leaving} onClick={leaving.confirm}>
            Leave
          </Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
