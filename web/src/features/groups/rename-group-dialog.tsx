import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { RenameGroupForm } from "~/features/groups/rename-group-form";
import { closeRenameGroupDialog, useGroupDialogsStore } from "~/state/group-dialogs-store";

export function RenameGroupDialog() {
  const group = useGroupDialogsStore((state) => state.renaming);

  return (
    <Dialog.Root
      open={group !== null}
      onOpenChange={(open) => {
        if (!open) closeRenameGroupDialog();
      }}
    >
      <DialogPopup className="max-w-sm">
        {group ? <RenameGroupForm key={group.id} group={group} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
