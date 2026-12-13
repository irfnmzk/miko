import type { Item } from "~/api/types";
import { ItemThought } from "~/api/types";
import { type ToolAction, toolAction } from "~/features/chat/tool-action";

export type WorkEntryIconName =
  | "brain"
  | "eye"
  | "globe"
  | "hammer"
  | "list-todo"
  | "search"
  | "square-pen"
  | "terminal"
  | "wrench";

const actionIconNames: Record<ToolAction, WorkEntryIconName> = {
  read: "eye",
  edit: "square-pen",
  command: "terminal",
  search: "search",
  fetch: "globe",
  think: "brain",
  other: "wrench",
};

export function actionIconName(action: ToolAction): WorkEntryIconName {
  return actionIconNames[action];
}

export function workEntryIconName(entry: Item): WorkEntryIconName {
  if (entry.kind === ItemThought) return "brain";
  return actionIconName(toolAction(entry.toolCall?.kind ?? ""));
}
