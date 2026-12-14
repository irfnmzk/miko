import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { CreateGroupForm } from "~/features/groups/create-group-form";
import { closeCreateGroupDialog, useGroupDialogsStore } from "~/state/group-dialogs-store";

export function CreateGroupDialog() {
  const open = useGroupDialogsStore((state) => state.creating);
  const session = useGroupDialogsStore((state) => state.createSession);

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) closeCreateGroupDialog();
      }}
    >
      <DialogPopup className="max-w-md">
        {open ? <CreateGroupForm key={session} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
