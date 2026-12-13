import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";
import { completedToolCallsTouchingFile } from "~/features/files/tool-call-file-touches";

function toolCallItem(id: string, toolCall: Partial<ToolCall>): Item {
  return {
    id,
    sessionId: "s1",
    kind: "tool_call",
    role: "",
    text: "",
    createdAt: "",
    updatedAt: "",
    toolCall: {
      id,
      title: "",
      kind: "edit",
      status: "completed",
      input: "",
      output: "",
      diffs: [],
      locations: [],
      ...toolCall,
    },
  };
}

describe("completedToolCallsTouchingFile", () => {
  it("lists completed tool calls whose locations or diffs name the file", () => {
    const items = [
      toolCallItem("a", { locations: ["/work/repo/src/app.ts"] }),
      toolCallItem("b", {
        diffs: [{ path: "/work/repo/src/app.ts", oldText: "", newText: "x" }],
      }),
      toolCallItem("c", { locations: ["/work/repo/src/other.ts"] }),
    ];
    expect(completedToolCallsTouchingFile(items, "/work/repo", "src/app.ts")).toBe("a,b");
  });

  it("ignores tool calls that are still running", () => {
    const items = [
      toolCallItem("a", { status: "in_progress", locations: ["/work/repo/src/app.ts"] }),
    ];
    expect(completedToolCallsTouchingFile(items, "/work/repo", "src/app.ts")).toBe("");
  });
});
