import type { Item, ToolCall } from "~/api/types";
import { ItemThought, ItemToolCall } from "~/api/types";

export function toolCallIsRunning(toolCall: ToolCall | undefined): boolean {
  return toolCall?.status === "pending" || toolCall?.status === "in_progress";
}

export function toolCallFailed(toolCall: ToolCall | undefined): boolean {
  return toolCall?.status === "failed";
}

export function workEntryFailed(entry: Item): boolean {
  return entry.kind === ItemToolCall && toolCallFailed(entry.toolCall);
}

export function toolCallLabel(toolCall: ToolCall | undefined): string {
  if (toolCall === undefined) return "Tool call";
  if (toolCall.kind === "execute" && toolCall.input.trim().length > 0) return toolCall.input.trim();
  return toolCall.title.trim() || "Tool call";
}

export function thoughtPreview(text: string): string {
  return text.replaceAll(/\s+/g, " ").trim();
}

export function workEntryLabel(entry: Item, active: boolean): string {
  if (entry.kind === ItemThought) return active ? "Thinking" : "Thought";
  return toolCallLabel(entry.toolCall);
}
