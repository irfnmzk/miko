import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";

import { createBot } from "~/api/client";
import { randomMascot } from "~/features/bots/mascot-parts";
import { useBotModelPicker } from "~/features/bots/use-bot-model-picker";
import { upsertBot } from "~/state/bots-store";
import { useNewChatStore } from "~/state/new-chat-store";
import { showSidebarView } from "~/state/sidebar-view-store";

export function useNewBotStarter() {
  const navigate = useNavigate();
  const model = useBotModelPicker();
  const requests = useNewChatStore((state) => state.botRequests);
  const handled = useRef(requests);

  useEffect(() => {
    if (requests === handled.current) return;
    handled.current = requests;
    const selection = model.selection ?? { harness: "", model: "", modelOptions: {} };
    createBot({ name: "", picture: randomMascot(), ...selection })
      .then(async (bot) => {
        upsertBot(bot);
        showSidebarView("bots");
        await navigate({ to: "/bots/$botId", params: { botId: bot.id } });
      })
      .catch((error: unknown) => console.error("Could not create a bot.", error));
  }, [requests, model.selection, navigate]);
}
