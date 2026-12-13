import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { botIsUnread, withBaselines, withSeen } from "~/features/bots/bot-unread";

const earlier = "2026-03-01T10:00:00Z";
const later = "2026-03-01T11:00:00Z";

describe("botIsUnread", () => {
  it("is unread when the last reply came after the chat was last open", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: later }), { bot: earlier }, null)).toBe(true);
  });

  it("is read when the chat was open after the last reply", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: earlier }), { bot: later }, null)).toBe(false);
  });

  it("is never unread while its chat is open", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: later }), { bot: earlier }, "bot")).toBe(false);
  });

  it("is read when the bot has not replied yet", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: "" }), { bot: "" }, null)).toBe(false);
  });

  it("treats a bot never seen before as read", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: later }), {}, null)).toBe(false);
  });

  it("makes the first reply unread after a baseline with no replies", () => {
    expect(botIsUnread(botFixture({ lastReplyAt: later }), { bot: "" }, null)).toBe(true);
  });
});

describe("withBaselines", () => {
  it("records the last reply time of bots seen for the first time", () => {
    const seen = withBaselines({ other: earlier }, [botFixture({ lastReplyAt: later })]);
    expect(seen).toEqual({ other: earlier, bot: later });
  });

  it("keeps the same object when every bot is known", () => {
    const seen = { bot: earlier };
    expect(withBaselines(seen, [botFixture({ lastReplyAt: later })])).toBe(seen);
  });

  it("makes a reply that arrives after the baseline unread", () => {
    const seen = withBaselines({}, [botFixture({ lastReplyAt: "" })]);
    expect(botIsUnread(botFixture({ lastReplyAt: later }), seen, null)).toBe(true);
  });
});

describe("withSeen", () => {
  it("stores the time the chat was open", () => {
    const now = new Date(later);
    const seen = withSeen({ bot: earlier }, botFixture({ lastReplyAt: earlier }), now);
    expect(seen).toEqual({ bot: now.toISOString() });
  });

  it("marks a reply stamped ahead of the local clock as read", () => {
    const bot = botFixture({ lastReplyAt: later });
    const seen = withSeen({}, bot, new Date(earlier));
    expect(botIsUnread(bot, seen, null)).toBe(false);
  });

  it("keeps the same object when nothing newer was seen", () => {
    const seen = { bot: later };
    expect(withSeen(seen, botFixture({ lastReplyAt: earlier }), new Date(earlier))).toBe(seen);
  });
});
