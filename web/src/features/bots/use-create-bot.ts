import { useNavigate } from "@tanstack/react-router";
import { type FormEvent, useState } from "react";

import { createBot, describeError } from "~/api/client";
import { type Mascot, randomMascot } from "~/features/bots/mascot-parts";
import { useBotModelPicker } from "~/features/bots/use-bot-model-picker";
import { closeCreateBotDialog } from "~/state/bot-dialogs-store";
import { upsertBot } from "~/state/bots-store";
import { showSidebarView } from "~/state/sidebar-view-store";

export function useCreateBot() {
  const navigate = useNavigate();
  const model = useBotModelPicker();
  const [name, setName] = useState("");
  const [mascot, setMascot] = useState<Mascot>(() => randomMascot());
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
        picture: mascot,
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
    mascot,
    reroll: () => setMascot(randomMascot()),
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
