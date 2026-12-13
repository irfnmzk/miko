import { Dialog } from "@base-ui/react/dialog";

import { DialogPopup } from "~/components/ui/dialog-popup";
import { RenameBotForm } from "~/features/bots/rename-bot-form";
import { closeRenameBotDialog, useBotDialogsStore } from "~/state/bot-dialogs-store";

export function RenameBotDialog() {
  const bot = useBotDialogsStore((state) => state.renaming);

  return (
    <Dialog.Root
      open={bot !== null}
      onOpenChange={(open) => {
        if (!open) closeRenameBotDialog();
      }}
    >
      <DialogPopup className="max-w-sm">
        {bot ? <RenameBotForm key={bot.id} bot={bot} /> : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
