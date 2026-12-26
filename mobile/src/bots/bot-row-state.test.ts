import { describe, expect, it } from "vite-plus/test";

import { rowBadgeOf } from "~/features/bots/row-badge";

describe("mobile bot row state", () => {
  it("shows the working spinner ahead of a recent reply", () => {
    expect(rowBadgeOf({ running: true, unread: true, needsYou: false })).toMatchObject({
      badge: "arc",
      tone: "working",
      label: "Working",
    });
  });

  it("shows a recent reply when the bot is idle", () => {
    expect(rowBadgeOf({ running: false, unread: true, needsYou: false })).toMatchObject({
      badge: "dots",
      tone: "working",
      label: "New reply",
    });
  });

  it("puts a needed answer above working and recent states", () => {
    expect(rowBadgeOf({ running: true, unread: true, needsYou: true })).toMatchObject({
      badge: "alert",
      tone: "needs",
      label: "Needs you",
    });
  });
});
