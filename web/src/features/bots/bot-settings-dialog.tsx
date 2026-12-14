import { Dialog } from "@base-ui/react/dialog";
import { Trash2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { BotSettingsSections } from "~/features/bots/bot-settings-section";
import {
  closeBotSettingsDialog,
  openDeleteBotDialog,
  useBotDialogsStore,
} from "~/state/bot-dialogs-store";
import { useBotsStore } from "~/state/bots-store";

export function BotSettingsDialog() {
  const botId = useBotDialogsStore((state) => state.settingsBotId);
  const bot = useBotsStore((state) => state.bots.find((each) => each.id === botId) ?? null);

  return (
    <Dialog.Root
      open={bot !== null}
      onOpenChange={(open) => {
        if (!open) closeBotSettingsDialog();
      }}
    >
      <DialogPopup className="max-w-md">
        {bot ? (
          <>
            <DialogHeader>
              <DialogTitle>Bot settings</DialogTitle>
            </DialogHeader>
            <DialogPanel>
              <BotSettingsSections bot={bot} />
            </DialogPanel>
            <DialogFooter>
              <Button
                type="button"
                variant="destructive-outline"
                className="sm:me-auto"
                onClick={() => openDeleteBotDialog(bot)}
              >
                <Trash2Icon />
                Delete bot
              </Button>
              <Dialog.Close render={<Button type="button" />}>Done</Dialog.Close>
            </DialogFooter>
          </>
        ) : null}
      </DialogPopup>
    </Dialog.Root>
  );
}
