import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";

import { findTaskOfThread } from "@/tasks/find-task";

describe("findTaskOfThread", () => {
  it("finds the task whose thread it is, in any bot's list", () => {
    const task = taskFixture({
      id: "t1",
      thread: {
        id: "th1",
        sessionId: "s1",
        summary: "",
        lastReply: "",
        startedBy: "",
        cleaned: false,
        worktrees: [],
      },
    });
    expect(findTaskOfThread({ a: [], b: [task] }, "th1")?.id).toBe("t1");
  });

  it("finds nothing for a thread no loaded task has", () => {
    expect(findTaskOfThread({ a: [taskFixture({ id: "t1" })] }, "th9")).toBeNull();
  });
});
