import type { Bot } from "~/api/types";

import { sortedBots } from "@/bots/bot-status";
import type { LiveWorkspace } from "@/live/live-store";
import type { Workspace } from "@/workspaces/workspaces-store";

export type BotListRow =
  | { kind: "workspace"; key: string; name: string; status: string }
  | { kind: "bot"; key: string; server: string; bot: Bot };

export function workspaceStatus(live: LiveWorkspace | undefined): string {
  if (live === undefined) return "Connecting…";
  if (live.error) return live.error;
  return live.connected ? "" : "Reconnecting…";
}

export function botListRows(
  workspaces: Workspace[],
  byServer: Record<string, LiveWorkspace>,
): BotListRow[] {
  return workspaces.flatMap((workspace): BotListRow[] => {
    const live = byServer[workspace.server];
    const header: BotListRow = {
      kind: "workspace",
      key: `workspace-${workspace.server}`,
      name: workspace.name,
      status: workspaceStatus(live),
    };
    const bots = sortedBots(live?.bots ?? []).map((bot): BotListRow => ({
      kind: "bot",
      key: `${workspace.server}-${bot.id}`,
      server: workspace.server,
      bot,
    }));
    return [header, ...bots];
  });
}
