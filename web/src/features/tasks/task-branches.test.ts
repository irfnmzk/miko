import { describe, expect, it } from "vite-plus/test";

import { branchLabel, taskBranches } from "~/features/tasks/task-branches";
import { taskFixture } from "~/features/tasks/task-fixture";

describe("taskBranches", () => {
  it("lists the worktrees of the task's thread", () => {
    const task = taskFixture({
      thread: {
        id: "t1",
        sessionId: "s1",
        summary: "",
        lastReply: "",
        startedBy: "bot",
        cleaned: false,
        worktrees: [{ repo: "miko", branch: "miko/fix-login", base: "origin/main" }],
      },
    });

    expect(taskBranches(task).map(branchLabel)).toEqual(["miko · miko/fix-login"]);
  });

  it("is empty for a task without a thread", () => {
    expect(taskBranches(taskFixture({}))).toEqual([]);
  });
});
