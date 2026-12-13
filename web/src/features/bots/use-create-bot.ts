import { useNavigate } from "@tanstack/react-router";
import { type FormEvent, useState } from "react";

import { createBot, describeError } from "~/api/client";
import {
  type BotPictureColor,
  type BotPictureShape,
  botPictureColors,
} from "~/features/bots/bot-picture-options";
import { useBotModelPicker } from "~/features/bots/use-bot-model-picker";
import { closeCreateBotDialog } from "~/state/bot-dialogs-store";
import { upsertBot } from "~/state/bots-store";
import { showSidebarView } from "~/state/sidebar-view-store";

function randomColor(): BotPictureColor {
  const index = Math.floor(Math.random() * botPictureColors.length);
  return botPictureColors[index] ?? "blue";
}

export function useCreateBot() {
  const navigate = useNavigate();
  const model = useBotModelPicker();
  const [name, setName] = useState("");
  const [shape, setShape] = useState<BotPictureShape>("circle");
  const [color, setColor] = useState<BotPictureColor>(randomColor);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const canCreate = name.trim().length > 0 && model.selection !== null && !creating;

  async function create() {
    if (!canCreate || model.selection === null) return;
    setCreating(true);
    setError(null);
    try {
      const bot = await createBot({
        name: name.trim(),
        pictureShape: shape,
        pictureColor: color,
        ...model.selection,
      });
      upsertBot(bot);
      closeCreateBotDialog();
      showSidebarView("bots");
      await navigate({ to: "/bots/$botId", params: { botId: bot.id } });
    } catch (cause) {
      setError(describeError(cause, "Could not create the bot."));
    } finally {
      setCreating(false);
    }
  }

  return {
    name,
    setName,
    shape,
    setShape,
    color,
    setColor,
    picker: model.picker,
    creating,
    canCreate,
    error,
    submit: (event: FormEvent) => {
      event.preventDefault();
      void create();
    },
  };
}
