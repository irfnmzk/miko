import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import { ChevronDownIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuRadioItem } from "~/components/ui/menu-radio-item";
import { BotField } from "~/features/bots/bot-field";
import { BotMoveStatus } from "~/features/bots/bot-move-status";
import { MoveBotDialog } from "~/features/bots/move-bot-dialog";
import { choosableComputers, computerName, noComputerValue } from "~/features/bots/move-text";
import { useMoveBot } from "~/features/bots/use-move-bot";
import { useComputersStore } from "~/state/computers-store";

export function BotComputerField({ bot }: { bot: Bot }) {
  const computers = useComputersStore((state) => state.computers);
  const moving = useMoveBot(bot);
  const current = computers.find((computer) => computer.id === bot.computerId);

  return (
    <BotField label="Computer">
      <MenuPrimitive.Root modal={false}>
        <MenuPrimitive.Trigger
          disabled={moving.moving}
          render={<Button type="button" variant="outline" className="justify-between" />}
        >
          <span className="truncate">{current?.name ?? "No computer"}</span>
          <ChevronDownIcon />
        </MenuPrimitive.Trigger>
        <MenuPopup align="start">
          <MenuPrimitive.RadioGroup
            value={bot.computerId}
            onValueChange={(value: unknown) => {
              if (typeof value === "string") moving.choose(value);
            }}
          >
            <MenuRadioItem value={noComputerValue} closeOnClick>
              No computer
            </MenuRadioItem>
            {choosableComputers(computers, bot.ownerId).map((computer) => (
              <MenuRadioItem key={computer.id} value={computer.id} closeOnClick>
                {computer.name}
              </MenuRadioItem>
            ))}
          </MenuPrimitive.RadioGroup>
        </MenuPopup>
      </MenuPrimitive.Root>
      {moving.move ? (
        <BotMoveStatus move={moving.move} computers={computers} onDismiss={moving.dismiss} />
      ) : (
        <p className="text-xs text-muted-foreground">
          Moving saves the bot's home folder and restores it there. Browser logins stay behind.
        </p>
      )}
      <MoveBotDialog
        botName={bot.name}
        computerName={computerName(computers, moving.chosenComputerId)}
        open={moving.chosenComputerId !== null}
        onConfirm={moving.confirmMove}
        onCancel={moving.cancelMove}
      />
      {moving.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {moving.error}
        </p>
      ) : null}
    </BotField>
  );
}
