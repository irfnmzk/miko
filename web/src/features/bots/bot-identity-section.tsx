import { Popover as PopoverPrimitive } from "@base-ui/react/popover";
import { useState } from "react";

import { describeError } from "~/api/client";
import type { Bot, UpdateBotRequest } from "~/api/types";
import { PopoverPopup } from "~/components/ui/popover-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { botPictureColor, botPictureShape } from "~/features/bots/bot-picture-options";
import { saveBot } from "~/features/bots/bot-updates";
import { InlineTextField } from "~/features/bots/inline-text-field";
import { PictureColorPicker } from "~/features/bots/picture-color-picker";
import { PictureShapePicker } from "~/features/bots/picture-shape-picker";

export function BotIdentitySection({ bot }: { bot: Bot }) {
  const [error, setError] = useState<string | null>(null);

  function save(change: UpdateBotRequest) {
    setError(null);
    saveBot(bot.id, change).catch((cause: unknown) => {
      setError(describeError(cause, "Could not save the change."));
    });
  }

  return (
    <section aria-label="Identity" className="flex flex-col items-center gap-2 px-4 pt-2 pb-5">
      <PopoverPrimitive.Root>
        <PopoverPrimitive.Trigger
          render={
            <button
              type="button"
              aria-label="Change picture"
              className="cursor-pointer rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring"
            />
          }
        >
          <BotAvatar bot={bot} className="size-16 text-xl" />
        </PopoverPrimitive.Trigger>
        <PopoverPopup side="bottom" align="center" padding="compact">
          <div className="flex flex-col gap-2">
            <PictureShapePicker
              name={bot.name}
              shape={botPictureShape(bot.pictureShape)}
              color={botPictureColor(bot)}
              onChange={(pictureShape) => save({ pictureShape })}
            />
            <PictureColorPicker
              color={bot.pictureColor}
              onChange={(pictureColor) => save({ pictureColor })}
            />
          </div>
        </PopoverPopup>
      </PopoverPrimitive.Root>
      <div className="w-full max-w-64 text-base font-medium">
        <InlineTextField
          key={bot.name}
          label="Name"
          value={bot.name}
          onSave={(name) => save({ name })}
        />
      </div>
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </section>
  );
}
