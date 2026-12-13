import type { Item, ToolCall } from "~/api/types";
import { ItemToolCall } from "~/api/types";
import { matchDiffFilePath } from "~/features/diff/diff-file-path";

function toolCallPaths(toolCall: ToolCall): string[] {
  return [...toolCall.locations, ...toolCall.diffs.map((diff) => diff.path)];
}

function touchesFile(toolCall: ToolCall, sessionFolder: string, path: string): boolean {
  return toolCallPaths(toolCall).some(
    (toolCallPath) => matchDiffFilePath(toolCallPath, sessionFolder, [path]) !== null,
  );
}

export function completedToolCallsTouchingFile(
  items: readonly Item[],
  sessionFolder: string,
  path: string,
): string {
  return items
    .filter((item) => {
      const toolCall = item.toolCall;
      if (item.kind !== ItemToolCall || toolCall === undefined) return false;
      return toolCall.status === "completed" && touchesFile(toolCall, sessionFolder, path);
    })
    .map((item) => item.id)
    .join(",");
}
