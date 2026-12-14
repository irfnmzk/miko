import { PinIcon, PinOffIcon } from "lucide-react";
import type { MouseEvent } from "react";

import type { Bot } from "~/api/types";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { togglePinned } from "~/features/bots/bot-updates";

function unpin(event: MouseEvent, bot: Bot) {
  event.preventDefault();
  event.stopPropagation();
  togglePinned(bot);
}

export function BotPinIndicator({ bot }: { bot: Bot }) {
  return (
    <LabeledTooltipTrigger
      render={
        <button
          type="button"
          aria-label={`Unpin ${bot.name}`}
          onClick={(event) => unpin(event, bot)}
          className="group/unpin inline-flex shrink-0 cursor-pointer items-center rounded-sm text-muted-foreground/65 outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
        />
      }
      label="Unpin"
    >
      <PinIcon
        aria-hidden
        className="size-3 shrink-0 group-hover/unpin:hidden group-focus-visible/unpin:hidden"
      />
      <PinOffIcon
        aria-hidden
        className="hidden size-3 shrink-0 group-hover/unpin:block group-focus-visible/unpin:block"
      />
    </LabeledTooltipTrigger>
  );
}
