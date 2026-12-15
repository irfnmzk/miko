import { Popover as PopoverPrimitive } from "@base-ui/react/popover";
import { useState } from "react";

import { describeError } from "~/api/client";
import type { Bot, UpdateBotRequest } from "~/api/types";
import { PopoverPopup } from "~/components/ui/popover-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotField } from "~/features/bots/bot-field";
import { saveBot } from "~/features/bots/bot-updates";
import { InlineTextField } from "~/features/bots/inline-text-field";
import { toMascot } from "~/features/bots/mascot-parts";
import { MascotPicker } from "~/features/bots/mascot-picker";

export function BotIdentitySection({ bot }: { bot: Bot }) {
  const [error, setError] = useState<string | null>(null);

  function save(change: UpdateBotRequest) {
    setError(null);
    saveBot(bot.id, change).catch((cause: unknown) => {
      setError(describeError(cause, "Could not save the change."));
    });
  }

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-end gap-3">
        <PopoverPrimitive.Root>
          <PopoverPrimitive.Trigger
            render={
              <button
                type="button"
                aria-label="Change picture"
                className="shrink-0 cursor-pointer rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring"
              />
            }
          >
            <BotAvatar bot={bot} className="size-9 text-sm" />
          </PopoverPrimitive.Trigger>
          <PopoverPopup side="bottom" align="start">
            <MascotPicker
              mascot={toMascot(bot.picture)}
              onChange={(picture) => save({ picture })}
            />
          </PopoverPopup>
        </PopoverPrimitive.Root>
        <div className="min-w-0 flex-1">
          <BotField label="Name">
            <InlineTextField
              key={bot.name}
              label="Name"
              value={bot.name}
              onSave={(name) => save({ name })}
            />
          </BotField>
        </div>
      </div>
      <BotField label="Tag">
        <InlineTextField
          key={bot.label}
          label="Tag"
          value={bot.label}
          placeholder="coding, research…"
          onSave={(label) => save({ label })}
        />
      </BotField>
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </div>
  );
}
