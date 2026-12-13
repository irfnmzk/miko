import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import {
  buildPromptHistoryEntries,
  stepPromptHistory,
  type PromptHistoryPosition,
} from "~/features/composer/composer-prompt-history";

function message(id: string, role: string, text: string): Item {
  const time = "2026-01-01T00:00:00Z";
  return { id, sessionId: "s", kind: "message", role, text, createdAt: time, updatedAt: time };
}

const entries = buildPromptHistoryEntries([
  message("m1", "user", "first"),
  message("a1", "assistant", "reply"),
  message("m2", "user", "second"),
  message("m3", "user", "third"),
]);

function backward(position: PromptHistoryPosition | null, currentPrompt: string) {
  return stepPromptHistory({ direction: "backward", entries, position, currentPrompt });
}

function forward(position: PromptHistoryPosition | null, currentPrompt: string) {
  return stepPromptHistory({ direction: "forward", entries, position, currentPrompt });
}

describe("stepPromptHistory", () => {
  it("walks back from the newest entry", () => {
    const first = backward(null, "");
    expect(first).toEqual({ position: { entryId: "m3", recalled: "third" }, prompt: "third" });
    expect(backward(first!.position, "third")?.prompt).toBe("second");
  });

  it("walks forward and empties the composer past the newest entry", () => {
    const newer = forward({ entryId: "m2", recalled: "second" }, "second");
    expect(newer?.prompt).toBe("third");
    expect(forward(newer!.position, "third")).toEqual({ position: null, prompt: "" });
  });

  it("treats an edited recall as a fresh draft", () => {
    const position = { entryId: "m3", recalled: "third" };
    expect(backward(position, "third edited")).toBeNull();
    expect(forward(position, "third edited")).toBeNull();
    expect(backward(position, "")?.position).toEqual({ entryId: "m3", recalled: "third" });
  });

  it("keeps one entry for a prompt sent twice in a row", () => {
    const repeated = buildPromptHistoryEntries([
      message("m1", "user", "again"),
      message("m2", "user", "again"),
    ]);
    expect(repeated).toEqual([{ id: "m2", prompt: "again" }]);
  });
});
