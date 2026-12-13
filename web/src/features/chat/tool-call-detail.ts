import type { ToolCall } from "~/api/types";

const emptyInputs = new Set(["", "{}", "[]", "null"]);

export function toolCallInputDetail(toolCall: ToolCall): string | null {
  if (toolCall.kind === "execute" || toolCall.diffs.length > 0) return null;
  const input = toolCall.input.trim();
  return emptyInputs.has(input) ? null : input;
}

export function toolCallHasDetails(toolCall: ToolCall): boolean {
  return (
    toolCallInputDetail(toolCall) !== null ||
    toolCall.output.trim().length > 0 ||
    toolCall.diffs.length > 0 ||
    toolCall.locations.length > 0
  );
}
