import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import { MonitorIcon, ServerIcon, TriangleAlertIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { MoveFailed } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuRadioItem } from "~/components/ui/menu-radio-item";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { Spinner } from "~/components/ui/spinner";
import { composerControlClassName } from "~/features/chat/composer-control-classes";
import {
  choosableComputers,
  computerChipText,
  computerName,
  isOnThisMachine,
  isOnUnreadyBuiltIn,
  noComputerValue,
} from "~/features/bots/move-text";
import { MoveBotDialog } from "~/features/bots/move-bot-dialog";
import { useMoveBot } from "~/features/bots/use-move-bot";
import { useComputersStore } from "~/state/computers-store";
import { openSettings } from "~/state/settings-store";
import { useSetupStore } from "~/state/setup-store";

function ChipIcon({
  moving,
  failed,
  builtIn,
}: {
  moving: boolean;
  failed: boolean;
  builtIn: boolean;
}) {
  if (moving) return <Spinner className="size-3.5" />;
  if (failed) return <TriangleAlertIcon className="text-warning" />;
  return builtIn ? <MonitorIcon /> : <ServerIcon />;
}

export function ComposerComputerPicker({ bot }: { bot: Bot }) {
  const computers = useComputersStore((state) => state.computers);
  const moving = useMoveBot(bot);
  const current = computers.find((computer) => computer.id === bot.computerId);
  const builtInReady = useSetupStore((state) => state.setup?.computer.ready ?? null);
  const notSetUp = isOnUnreadyBuiltIn(bot, builtInReady);
  const failed = moving.move?.step === MoveFailed;
  const label = computerChipText(bot, computers, notSetUp);

  return (
    <>
      <MenuPrimitive.Root modal={false}>
        <MenuPrimitive.Trigger
          disabled={moving.moving}
          render={
            <button
              type="button"
              aria-label={`Computer: ${label}`}
              className={composerControlClassName("sm", "max-w-64 min-w-0 shrink")}
            />
          }
        >
          <ChipIcon
            moving={moving.moving}
            failed={failed || notSetUp}
            builtIn={isOnThisMachine(current)}
          />
          <span className="min-w-0 truncate max-sm:sr-only" data-composer-control-label>
            {label}
          </span>
        </MenuPrimitive.Trigger>
        <MenuPopup align="end" side="top" className="max-w-72">
          <p className="px-2 py-1.5 text-xs text-muted-foreground sm:hidden">{label}</p>
          {failed && moving.move ? (
            <>
              <p className="px-2 py-1.5 text-xs text-destructive-foreground">{moving.move.error}</p>
              <MenuItem onClick={moving.dismiss}>Dismiss</MenuItem>
              <MenuSeparator />
            </>
          ) : null}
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
          <MenuSeparator />
          <MenuItem onClick={() => openSettings("computers")}>Manage computers…</MenuItem>
        </MenuPopup>
      </MenuPrimitive.Root>
      <MoveBotDialog
        botName={bot.name}
        computerName={computerName(computers, moving.chosenComputerId)}
        open={moving.chosenComputerId !== null}
        onConfirm={moving.confirmMove}
        onCancel={moving.cancelMove}
      />
    </>
  );
}
