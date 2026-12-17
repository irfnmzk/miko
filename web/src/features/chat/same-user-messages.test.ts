import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { sameUserMessages } from "~/features/chat/same-user-messages";

function message(id: string, role: string, text: string): Item {
  return { id, sessionId: "s", kind: "message", role, text, createdAt: "", updatedAt: "" };
}

describe("sameUserMessages", () => {
  const asked = message("u1", "user", "hello");

  it("ignores a streaming reply", () => {
    const reply = message("a1", "assistant", "Hi");
    expect(sameUserMessages([asked, reply], [asked, { ...reply, text: "Hi there" }])).toBe(true);
  });

  it("notices a new message from the user", () => {
    expect(sameUserMessages([asked], [asked, message("u2", "user", "again")])).toBe(false);
  });
});
