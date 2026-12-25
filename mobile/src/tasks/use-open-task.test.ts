import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";

import { taskChatRoute } from "@/tasks/task-chat-route";

describe("taskChatRoute", () => {
  it("marks a task thread so its chat has no bot navigation", () => {
    const task = taskFixture({
      id: "task-1",
      botId: "bot-1",
      title: "Publish the app",
      thread: {
        id: "thread-1",
        sessionId: "session-1",
        summary: "",
        lastReply: "",
        startedBy: "",
        cleaned: false,
        worktrees: [],
      },
    });

    expect(taskChatRoute("http://miko.test", task)).toEqual({
      server: "http://miko.test",
      sessionId: "session-1",
      botId: "bot-1",
      title: "Publish the app",
      taskId: "task-1",
    });
  });

  it("keeps an unstarted task out of chat", () => {
    expect(taskChatRoute("http://miko.test", taskFixture({ thread: undefined }))).toBeNull();
  });
});
