import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";

import { isLongDetail, workEntryDetail } from "@/chat/work-entry-detail";

function toolCall(change: Partial<ToolCall>): ToolCall {
  return {
    id: "call-1",
    title: "",
    kind: "execute",
    status: "completed",
    input: "",
    output: "",
    diffs: [],
    locations: [],
    ...change,
  };
}

function item(change: Partial<Item>): Item {
  return {
    id: "item-1",
    sessionId: "chat-1",
    kind: "tool_call",
    role: "assistant",
    text: "",
    createdAt: "2026-12-24T00:00:00Z",
    updatedAt: "2026-12-24T00:00:00Z",
    ...change,
  };
}

describe("work entry details", () => {
  it("shows a command and its output", () => {
    const detail = workEntryDetail(
      item({ toolCall: toolCall({ input: "make test", output: "ok\n" }) }),
    );
    expect(detail?.command).toBe("make test");
    expect(detail?.output).toBe("ok");
    expect(detail?.input).toBe("");
  });

  it("keeps only the last forty lines of long output", () => {
    const output = Array.from({ length: 45 }, (_, index) => `line ${index + 1}`).join("\n");
    const detail = workEntryDetail(item({ toolCall: toolCall({ input: "ls", output }) }));
    expect(detail?.hiddenOutputLines).toBe(5);
    expect(detail?.output.startsWith("line 6\n")).toBe(true);
  });

  it("lists each changed file once", () => {
    const diff = { path: "src/app.ts", oldText: "a", newText: "b" };
    const detail = workEntryDetail(
      item({ toolCall: toolCall({ kind: "edit", diffs: [diff], locations: ["src/app.ts"] }) }),
    );
    expect(detail?.paths).toEqual(["src/app.ts"]);
  });

  it("has nothing to open for a step with no details", () => {
    expect(workEntryDetail(item({ toolCall: toolCall({ kind: "read" }) }))).toBeNull();
    expect(workEntryDetail(item({ kind: "thought", text: "  " }))).toBeNull();
  });

  it("opens a thought to its full text", () => {
    expect(workEntryDetail(item({ kind: "thought", text: "Check the logs" }))?.thought).toBe(
      "Check the logs",
    );
  });

  it("folds details longer than eight lines behind Show more", () => {
    expect(isLongDetail("one\ntwo")).toBe(false);
    expect(isLongDetail(Array.from({ length: 9 }, () => "line").join("\n"))).toBe(true);
    expect(isLongDetail("x".repeat(500))).toBe(true);
  });
});
