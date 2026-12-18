import { describe, expect, it } from "vite-plus/test";

import { rowBadgeOf } from "~/features/bots/row-badge";

describe("rowBadgeOf", () => {
  it("puts needing the user above working and a new reply", () => {
    expect(rowBadgeOf({ running: true, unread: true, needsYou: true })?.badge).toBe("alert");
    expect(rowBadgeOf({ running: true, unread: true, needsYou: false })?.badge).toBe("arc");
    expect(rowBadgeOf({ running: false, unread: true, needsYou: false })?.badge).toBe("dots");
  });

  it("shows nothing for a quiet bot", () => {
    expect(rowBadgeOf({ running: false, unread: false, needsYou: false })).toBeNull();
  });
});
