import type { Item } from "~/api/types";
import { ItemThought, ItemToolCall } from "~/api/types";
import { toolCallFailed } from "~/features/chat/tool-call-status";
import { type ToolAction, toolAction } from "~/features/chat/tool-action";
import { actionIconName, type WorkEntryIconName } from "~/features/chat/work-entry-icon-name";

type SummaryAction = "read" | "edit" | "command" | "search" | "other";

interface ActionGroup {
  action: SummaryAction;
  entries: Item[];
}

export interface WorkSummary {
  summary: string;
  iconName: WorkEntryIconName;
  hasFailure: boolean;
}

function plural(count: number, one: string, other: string): string {
  return count === 1 ? one : other;
}

function summaryAction(action: ToolAction): SummaryAction {
  if (action === "fetch" || action === "think") return "other";
  return action;
}

function entryAction(entry: Item): ToolAction {
  return toolAction(entry.toolCall?.kind ?? "");
}

function actionPriority(action: SummaryAction): number {
  if (action === "command" || action === "edit") return 0;
  if (action === "other") return 2;
  return 1;
}

function entryFiles(action: SummaryAction, entry: Item): string[] {
  const toolCall = entry.toolCall;
  if (toolCall === undefined) return [];
  if (action === "edit") {
    return [...toolCall.diffs.map((diff) => diff.path), ...toolCall.locations];
  }
  return toolCall.locations;
}

function actionCount(group: ActionGroup): number {
  if (group.action !== "edit" && group.action !== "read") return group.entries.length;
  const files = new Set<string>();
  let entriesWithoutFiles = 0;
  for (const entry of group.entries) {
    const paths = entryFiles(group.action, entry);
    if (paths.length === 0) entriesWithoutFiles += 1;
    for (const path of paths) files.add(path);
  }
  return files.size + entriesWithoutFiles;
}

const actionLabels: Record<SummaryAction, (count: number) => string> = {
  read: (count) => `Read ${count} ${plural(count, "file", "files")}`,
  edit: (count) => `Changed ${count} ${plural(count, "file", "files")}`,
  command: (count) => `Ran ${count} ${plural(count, "command", "commands")}`,
  search: () => "Searched files",
  other: (count) => `Used ${count} ${plural(count, "tool", "tools")}`,
};

function joinClauses(items: string[]): string {
  if (items.length < 2) return items[0] ?? "";
  if (items.length === 2) return `${items[0]} and ${items[1]}`;
  return `${items.slice(0, -1).join(", ")}, and ${items.at(-1)}`;
}

function groupByAction(entries: Item[]): ActionGroup[] {
  const groups = new Map<SummaryAction, ActionGroup>();
  for (const entry of entries) {
    const action = summaryAction(entryAction(entry));
    const group = groups.get(action);
    if (group) group.entries.push(entry);
    else groups.set(action, { action, entries: [entry] });
  }
  return [...groups.values()];
}

function selectedGroups(groups: ActionGroup[]): ActionGroup[] {
  const ranked = groups.map((group, index) => ({ group, index }));
  const byPriority = ranked.toSorted(
    (first, second) =>
      actionPriority(first.group.action) - actionPriority(second.group.action) ||
      first.index - second.index,
  );
  return byPriority
    .slice(0, 2)
    .toSorted((first, second) => first.index - second.index)
    .map(({ group }) => group);
}

function toolSummary(toolEntries: Item[]): string {
  const selected = selectedGroups(groupByAction(toolEntries));
  const labels = selected.map((group) => actionLabels[group.action](actionCount(group)));
  const shownCount = selected.reduce((count, group) => count + group.entries.length, 0);
  const remainingCount = toolEntries.length - shownCount;
  if (remainingCount > 0) {
    labels.push(`Performed ${remainingCount} other ${plural(remainingCount, "action", "actions")}`);
  }
  const sentence = labels.map((label, index) =>
    index === 0 ? label : label.charAt(0).toLowerCase() + label.slice(1),
  );
  return joinClauses(sentence);
}

function summaryIconName(toolEntries: Item[]): WorkEntryIconName {
  const actions = new Set(toolEntries.map(entryAction));
  const [onlyAction] = actions;
  if (actions.size !== 1 || onlyAction === undefined) return "hammer";
  return actionIconName(onlyAction);
}

function thoughtSummary(count: number): string {
  return count === 1 ? "Thought" : `Thought (×${count})`;
}

export function summarizeWork(entries: Item[]): WorkSummary {
  const toolEntries = entries.filter((entry) => entry.kind === ItemToolCall);
  if (toolEntries.length === 0) {
    const thoughtCount = entries.filter((entry) => entry.kind === ItemThought).length;
    return { summary: thoughtSummary(thoughtCount), iconName: "brain", hasFailure: false };
  }
  return {
    summary: toolSummary(toolEntries),
    iconName: summaryIconName(toolEntries),
    hasFailure: toolCallFailed(toolEntries.at(-1)?.toolCall),
  };
}
