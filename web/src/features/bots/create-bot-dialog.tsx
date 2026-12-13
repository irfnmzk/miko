import { Dialog } from "@base-ui/react/dialog";

import { CreateBotForm } from "~/features/bots/create-bot-form";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { closeCreateBotDialog, useBotDialogsStore } from "~/state/bot-dialogs-store";

export function CreateBotDialog() {
  const open = useBotDialogsStore((state) => state.creating);
  const session = useBotDialogsStore((state) => state.createSession);

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) closeCreateBotDialog();
      }}
    >
      <DialogPopup className="max-w-md">
        {open ? <CreateBotForm key={session} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
