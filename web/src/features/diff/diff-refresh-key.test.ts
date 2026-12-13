import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";
import { completedFileChangesKey } from "~/features/diff/diff-refresh-key";

function toolCallItem(id: string, toolCall: Partial<ToolCall>): Item {
  return {
    id,
    sessionId: "session",
    kind: "tool_call",
    role: "",
    text: "",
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
    createdAt: "",
    updatedAt: "",
  };
}

describe("completedFileChangesKey", () => {
  it("lists completed edit, delete and move tool calls", () => {
    const items = [
      toolCallItem("edit", { kind: "edit" }),
      toolCallItem("delete", { kind: "delete" }),
      toolCallItem("move", { kind: "move" }),
    ];
    expect(completedFileChangesKey(items)).toBe("edit,delete,move");
  });

  it("skips tool calls that are still running or failed", () => {
    const items = [
      toolCallItem("running", { status: "in_progress" }),
      toolCallItem("failed", { status: "failed" }),
    ];
    expect(completedFileChangesKey(items)).toBe("");
  });

  it("skips tool calls that do not change files", () => {
    expect(completedFileChangesKey([toolCallItem("read", { kind: "read" })])).toBe("");
  });

  it("changes when an edit completes", () => {
    const running = [toolCallItem("edit", { status: "in_progress" })];
    const completed = [toolCallItem("edit", { status: "completed" })];
    expect(completedFileChangesKey(running)).not.toBe(completedFileChangesKey(completed));
  });
});
