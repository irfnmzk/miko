import { emptyWorkspace, type LiveWorkspace, useLiveStore } from "@/live/live-store";
import { useServer } from "@/workspaces/server-context";

export function useLive<Selected>(select: (workspace: LiveWorkspace) => Selected): Selected {
  const server = useServer();
  return useLiveStore((state) => select(state.byServer[server] ?? emptyWorkspace));
}
