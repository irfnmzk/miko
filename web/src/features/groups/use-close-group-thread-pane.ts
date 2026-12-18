import { useNavigate } from "@tanstack/react-router";

import { openBotDetails } from "~/state/bot-details-store";

export function useCloseGroupThreadPane(groupId: string) {
  const navigate = useNavigate();

  return () => {
    openBotDetails();
    void navigate({ to: "/groups/$groupId", params: { groupId }, search: {} });
  };
}
