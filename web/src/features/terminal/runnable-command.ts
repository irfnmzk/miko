import type { ToolCall } from "~/api/types";

export function runnableCommand(toolCall: ToolCall | undefined): string | null {
  if (toolCall?.kind !== "execute") return null;
  const command = toolCall.input.trim();
  const looksLikeStructuredInput = command.startsWith("{") || command.startsWith("[");
  return command.length > 0 && !looksLikeStructuredInput ? command : null;
}
