import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";
import { summarizeWork } from "~/features/chat/work-summary";

function toolItem(id: string, patch: Partial<ToolCall>): Item {
  return {
    id,
    sessionId: "session",
    kind: "tool_call",
    role: "",
    text: "",
    createdAt: "",
    updatedAt: "",
    toolCall: {
      id,
      title: "",
      kind: "other",
      status: "completed",
      input: "",
      output: "",
      diffs: [],
      locations: [],
      ...patch,
    },
  };
}

describe("summarizeWork", () => {
  it("names commands and changed files", () => {
    const summary = summarizeWork([
      toolItem("one", { kind: "execute" }),
      toolItem("two", { kind: "execute" }),
      toolItem("three", { kind: "edit", diffs: [{ path: "a.ts", oldText: "", newText: "x" }] }),
    ]);
    expect(summary.summary).toBe("Ran 2 commands and changed 1 file");
    expect(summary.iconName).toBe("hammer");
  });

  it("counts the remaining actions past the first two", () => {
    const summary = summarizeWork([
      toolItem("one", { kind: "execute" }),
      toolItem("two", { kind: "edit" }),
      toolItem("three", { kind: "read", locations: ["a.ts"] }),
    ]);
    expect(summary.summary).toBe("Ran 1 command, changed 1 file, and performed 1 other action");
  });

  it("flags a failure when the latest tool call failed", () => {
    const summary = summarizeWork([toolItem("one", { kind: "read", status: "failed" })]);
    expect(summary.hasFailure).toBe(true);
    expect(summary.iconName).toBe("eye");
  });
});
