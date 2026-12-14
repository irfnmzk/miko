import { useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";

import { firstBot } from "~/features/bots/bot-sidebar-list";
import { useBotsStore } from "~/state/bots-store";
import { useSidebarViewStore } from "~/state/sidebar-view-store";

export function useOpenFirstBot(): { opening: boolean } {
  const navigate = useNavigate();
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const onBotsView = useSidebarViewStore((state) => state.view === "bots");
  const target = useBotsStore((state) => (onBotsView ? firstBot(state.bots) : null));
  const targetId = target?.id ?? null;

  useEffect(() => {
    if (targetId === null) return;
    void navigate({ to: "/bots/$botId", params: { botId: targetId }, replace: true });
  }, [navigate, targetId]);

  return { opening: onBotsView && (!botsLoaded || targetId !== null) };
}
