import type { Bot } from "~/api/types";
import type { GroupActivityLine } from "~/features/groups/group-members";

const namedBots = 2;

export interface ActivitySummary {
  state: GroupActivityLine["state"];
  bots: Bot[];
  names: string;
  rest: string;
}

export function joinNames(bots: readonly Bot[]): string {
  const names = bots.map((bot) => bot.name);
  if (names.length <= namedBots) return names.join(" and ");
  const others = names.length - namedBots;
  return `${names.slice(0, namedBots).join(", ")} and ${others} more`;
}

function restText(state: GroupActivityLine["state"], count: number): string {
  if (state === "working") return count === 1 ? "is working…" : "are working…";
  return count === 1
    ? "will answer after its current work"
    : "will answer after their current work";
}

function summaryOf(lines: GroupActivityLine[], state: GroupActivityLine["state"]) {
  const bots = lines.filter((line) => line.state === state).map((line) => line.bot);
  if (bots.length === 0) return null;
  return { state, bots, names: joinNames(bots), rest: restText(state, bots.length) };
}

export function summarizeActivity(lines: GroupActivityLine[]): ActivitySummary[] {
  return [summaryOf(lines, "working"), summaryOf(lines, "waiting")].filter(
    (summary): summary is ActivitySummary => summary !== null,
  );
}
