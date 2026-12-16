import { describe, expect, it } from "vite-plus/test";

import { threadEventVerb } from "~/features/chat/thread-event-text";

function mention(event: string) {
  return { id: "t1", botId: "dev", title: "Linux container summary", event };
}

describe("threadEventVerb", () => {
  it("says what happened to the thread", () => {
    expect(threadEventVerb(mention("started"))).toBe("started");
    expect(threadEventVerb(mention("ready"))).toBe("is ready");
    expect(threadEventVerb(mention("closed"))).toBe("was closed");
    expect(threadEventVerb(mention("note"))).toBe("sent a note");
    expect(threadEventVerb(mention("finished"))).toBe("finished");
  });
});
