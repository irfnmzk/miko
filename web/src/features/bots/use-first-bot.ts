import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";

import { createFirstBot } from "~/api/client";
import { randomMascot } from "~/features/bots/mascot-parts";
import { useOwnBots } from "~/features/members/use-own-bots";
import { upsertBot, useBotsStore } from "~/state/bots-store";
import { isAgentReady, useSetupStore } from "~/state/setup-store";
import { showSidebarView } from "~/state/sidebar-view-store";

export function useFirstBot() {
  const navigate = useNavigate();
  const agentReady = useSetupStore((state) => state.setup !== null && isAgentReady(state.setup));
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const ownBotCount = useOwnBots().length;
  const empty = botsLoaded && ownBotCount === 0;
  const asked = useRef(false);

  useEffect(() => {
    if (!agentReady || !empty || asked.current) return;
    asked.current = true;
    createFirstBot({ name: "", picture: randomMascot(), harness: "", model: "", modelOptions: {} })
      .then(async (bot) => {
        if (bot === null) return;
        upsertBot(bot);
        showSidebarView("bots");
        await navigate({ to: "/bots/$botId", params: { botId: bot.id } });
      })
      .catch((error: unknown) => console.error("Could not create the first bot.", error));
  }, [agentReady, empty, navigate]);
}
