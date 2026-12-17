import { useNavigate } from "@tanstack/react-router";

export function useOpenTaskDraft() {
  const navigate = useNavigate();

  return (botId: string, draft: string) => {
    void navigate({ to: "/bots/$botId", params: { botId }, search: { draft } });
  };
}
