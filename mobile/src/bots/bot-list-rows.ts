import type { Bot } from "~/api/types";
import {
  buildChatList,
  type ChatEntry,
  chatEntries,
  needsOtherHeading,
} from "~/features/chats/chat-list";

import type { LiveWorkspace } from "@/live/live-store";
import type { Workspace } from "@/workspaces/workspaces-store";

export type BotListRow =
  | { kind: "workspace"; key: string; name: string; status: string }
  | { kind: "heading"; key: string; label: string }
  | { kind: "bot"; key: string; server: string; bot: Bot };

const noFilter = { query: "", tag: "" };

export function workspaceStatus(live: LiveWorkspace | undefined): string {
  if (live === undefined) return "Connecting…";
  if (live.error) return live.error;
  return live.connected ? "" : "Reconnecting…";
}

function botRows(server: string, bots: readonly Bot[]): BotListRow[] {
  return bots.map((bot) => ({ kind: "bot", key: `${server}-${bot.id}`, server, bot }));
}

function entryBots(entries: readonly ChatEntry[]): Bot[] {
  return entries.map((entry) => entry.bot);
}

function group(server: string, key: string, label: string, bots: readonly Bot[]): BotListRow[] {
  if (bots.length === 0) return [];
  const heading: BotListRow = { kind: "heading", key: `${server}-${key}`, label };
  return [heading, ...botRows(server, bots)];
}

function sharedBots(live: LiveWorkspace): Bot[] {
  return live.bots
    .filter((bot) => bot.ownerId !== live.myId && !bot.hidden)
    .toSorted((left, right) => Date.parse(right.createdAt) - Date.parse(left.createdAt));
}

function workspaceBotRows(server: string, live: LiveWorkspace): BotListRow[] {
  const own = live.bots.filter((bot) => bot.ownerId === live.myId);
  const list = buildChatList(chatEntries(own), live.sections, own, noFilter);
  const other = entryBots(list.other);
  return [
    ...group(server, "pinned", "Pinned", entryBots(list.pinned)),
    ...list.sections.flatMap((part) =>
      group(server, `section-${part.section.id}`, part.section.name, entryBots(part.entries)),
    ),
    ...(needsOtherHeading(list) ? group(server, "other", "Other", other) : botRows(server, other)),
    ...group(server, "shared", "Shared with you", sharedBots(live)),
  ];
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
    if (live === undefined) return [header];
    return [header, ...workspaceBotRows(workspace.server, live)];
  });
}
