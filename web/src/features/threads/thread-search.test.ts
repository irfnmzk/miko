import { describe, expect, it } from "vite-plus/test";

import {
  botChatSearch,
  mobileBackBotId,
  openThreadId,
  threadSearch,
  groupChatSearch,
} from "~/features/threads/thread-search";

describe("mobileBackBotId", () => {
  it("goes back to the main chat when the thread was opened from it", () => {
    expect(mobileBackBotId({ botId: "dev", threadId: "t1" }, { from: "main" })).toBe("dev");
  });

  it("goes back to the chat list when the thread was opened from the chat list", () => {
    expect(mobileBackBotId({ botId: "dev", threadId: "t1" }, {})).toBeNull();
  });

  it("goes back to the chat list outside a thread", () => {
    expect(mobileBackBotId({ botId: "dev" }, { from: "main" })).toBeNull();
  });
});

describe("threadSearch", () => {
  it("keeps only a known origin", () => {
    expect(threadSearch({ from: "main" })).toEqual({ from: "main" });
    expect(threadSearch({ from: "elsewhere" })).toEqual({});
  });

  it("keeps the full page asked for from the side panel", () => {
    expect(threadSearch({ from: "main", full: true })).toEqual({ from: "main", full: true });
    expect(threadSearch({ full: "true" })).toEqual({ full: true });
    expect(threadSearch({ full: "yes" })).toEqual({});
  });
});

describe("botChatSearch", () => {
  it("keeps the thread shown beside the main chat", () => {
    expect(botChatSearch({ thread: "t1" })).toEqual({ thread: "t1" });
  });

  it("keeps a draft for a new task or a task without a thread, but a thread wins", () => {
    expect(botChatSearch({ draft: "new" })).toEqual({ draft: "new" });
    expect(botChatSearch({ draft: "a1b2c3d4" })).toEqual({ draft: "a1b2c3d4" });
    expect(botChatSearch({ thread: "t1", draft: "new" })).toEqual({ thread: "t1" });
    expect(botChatSearch({ draft: "" })).toEqual({});
  });

  it("drops an empty or malformed thread", () => {
    expect(botChatSearch({ thread: "" })).toEqual({});
    expect(botChatSearch({ thread: 4 })).toEqual({});
  });
});

describe("openThreadId", () => {
  it("finds the thread from the thread page or from the side pane", () => {
    expect(openThreadId({ threadId: "t1" }, {})).toBe("t1");
    expect(openThreadId({}, { thread: "t2" })).toBe("t2");
    expect(openThreadId({}, {})).toBeNull();
  });
});

describe("groupChatSearch", () => {
  it("opens a task beside the group only with both its bot and its thread", () => {
    expect(groupChatSearch({ bot: "b1", thread: "t1" })).toEqual({ bot: "b1", thread: "t1" });
    expect(groupChatSearch({ thread: "t1" })).toEqual({});
    expect(groupChatSearch({ bot: "", thread: "t1" })).toEqual({});
  });
});
