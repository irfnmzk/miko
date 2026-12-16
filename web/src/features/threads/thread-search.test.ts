import { describe, expect, it } from "vite-plus/test";

import { mobileBackBotId, threadSearch } from "~/features/threads/thread-search";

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
});
