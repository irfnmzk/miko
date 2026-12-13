import { Dialog } from "@base-ui/react/dialog";

import { CommandDialogPopup } from "~/components/ui/command-dialog-popup";
import { AddProjectDialogContent } from "~/features/projects/add-project-dialog-content";
import {
  closeAddProjectDialog,
  useAddProjectDialogStore,
} from "~/features/projects/add-project-dialog-store";

export function AddProjectDialog() {
  const open = useAddProjectDialogStore((state) => state.open);
  const session = useAddProjectDialogStore((state) => state.session);

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) closeAddProjectDialog();
      }}
    >
      <CommandDialogPopup aria-label="Add project">
        {open ? <AddProjectDialogContent key={session} /> : null}
      </CommandDialogPopup>
    </Dialog.Root>
  );
}
