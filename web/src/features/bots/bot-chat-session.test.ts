import { describe, expect, it } from "vite-plus/test";

import type { Session } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { botChatSession } from "~/features/bots/bot-chat-session";

const known: Session = {
  id: "session",
  title: "Scout",
  location: "bot",
  cwd: "/home/bots/scout",
  projectId: "",
  branch: "",
  baseBranch: "",
  harness: "kiro",
  model: "claude",
  modelOptions: { effort: "high" },
  running: false,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

describe("botChatSession", () => {
  it("keeps the model of a chat session it has seen", () => {
    const session = botChatSession(botFixture(), known);
    expect(session.model).toBe("claude");
    expect(session.modelOptions).toEqual({ effort: "high" });
  });

  it("takes the running state from the bot", () => {
    expect(botChatSession(botFixture({ running: true }), known).running).toBe(true);
  });

  it("stands in for a chat session it has not seen yet", () => {
    const session = botChatSession(botFixture({ sessionId: "chat", running: true }), undefined);
    expect(session).toMatchObject({ id: "chat", location: "bot", harness: "", running: true });
  });
});
