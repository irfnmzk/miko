import { AlertDialog } from "@base-ui/react/alert-dialog";

import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";

export function MoveBotDialog({
  botName,
  computerName,
  open,
  onConfirm,
  onCancel,
}: {
  botName: string;
  computerName: string;
  open: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  return (
    <AlertDialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) onCancel();
      }}
    >
      <AlertDialogPopup>
        <AlertDialogHeader>
          <AlertDialogTitle>
            Move {botName} to {computerName}?
          </AlertDialogTitle>
          <AlertDialogDescription>
            Moving can lose some work. Files that weren't saved yet, files on a PC and browser
            logins stay behind.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
          <Button onClick={onConfirm}>Move</Button>
        </AlertDialogFooter>
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
