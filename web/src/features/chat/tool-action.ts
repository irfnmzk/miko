export type ToolAction = "read" | "edit" | "command" | "search" | "fetch" | "think" | "other";

export function toolAction(kind: string): ToolAction {
  switch (kind) {
    case "read":
      return "read";
    case "edit":
    case "delete":
    case "move":
      return "edit";
    case "execute":
      return "command";
    case "search":
      return "search";
    case "fetch":
      return "fetch";
    case "think":
      return "think";
  }
  return "other";
}
