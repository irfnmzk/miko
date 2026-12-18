import { describe, expect, it } from "vite-plus/test";

import { isFreshMessage } from "~/features/chat/fresh-message";

const now = Date.parse("2026-12-18T10:00:30Z");

describe("isFreshMessage", () => {
  it("animates a message that just arrived", () => {
    expect(isFreshMessage("2026-12-18T10:00:25Z", now)).toBe(true);
  });

  it("leaves older history still", () => {
    expect(isFreshMessage("2026-12-18T09:00:00Z", now)).toBe(false);
    expect(isFreshMessage("", now)).toBe(false);
  });
});
