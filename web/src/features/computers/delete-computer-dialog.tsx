import { AlertDialog } from "@base-ui/react/alert-dialog";

import type { Computer } from "~/api/types";
import { AlertDialogDescription } from "~/components/ui/alert-dialog-description";
import { AlertDialogFooter } from "~/components/ui/alert-dialog-footer";
import { AlertDialogHeader } from "~/components/ui/alert-dialog-header";
import { AlertDialogPopup } from "~/components/ui/alert-dialog-popup";
import { AlertDialogTitle } from "~/components/ui/alert-dialog-title";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { confirmLabel, stepDescription } from "~/features/computers/delete-computer-text";
import { useDeleteComputer } from "~/features/computers/use-delete-computer";
import { showDeleteComputer, useComputerDialogsStore } from "~/state/computer-dialogs-store";
import { useComputersStore } from "~/state/computers-store";

function DeleteComputerContent({ computer }: { computer: Computer }) {
  const deletion = useDeleteComputer(computer);

  return (
    <>
      <AlertDialogHeader>
        <AlertDialogTitle>Delete {computer.name}?</AlertDialogTitle>
        <AlertDialogDescription>
          {stepDescription(deletion.step, computer, deletion.reason)}
        </AlertDialogDescription>
        {deletion.error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {deletion.error}
          </p>
        ) : null}
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialog.Close render={<Button variant="outline" />}>Cancel</AlertDialog.Close>
        <Button variant="destructive" disabled={deletion.busy} onClick={deletion.confirm}>
          {deletion.busy ? <Spinner /> : null}
          {confirmLabel(deletion.step)}
        </Button>
      </AlertDialogFooter>
    </>
  );
}

export function DeleteComputerDialog() {
  const deletingId = useComputerDialogsStore((state) => state.deletingId);
  const computer = useComputersStore((state) =>
    state.computers.find((each) => each.id === deletingId),
  );

  return (
    <AlertDialog.Root
      open={computer !== undefined}
      onOpenChange={(open) => {
        if (!open) showDeleteComputer(null);
      }}
    >
      <AlertDialogPopup>
        {computer ? <DeleteComputerContent key={computer.id} computer={computer} /> : null}
      </AlertDialogPopup>
    </AlertDialog.Root>
  );
}
