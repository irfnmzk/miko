import { useNavigate } from "@tanstack/react-router";

import { openBotDetails } from "~/state/bot-details-store";

export function useCloseThreadPane(botId: string) {
  const navigate = useNavigate();

  return () => {
    openBotDetails();
    void navigate({ to: "/bots/$botId", params: { botId }, search: {} });
  };
}
