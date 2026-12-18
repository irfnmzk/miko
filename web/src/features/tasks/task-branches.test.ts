import { describe, expect, it } from "vite-plus/test";

import type { TaskWorktree } from "~/api/types";
import { branchName, otherBranchesText, taskBranches } from "~/features/tasks/task-branches";
import { taskFixture } from "~/features/tasks/task-fixture";

const login: TaskWorktree = { repo: "miko", branch: "miko/fix-login", base: "origin/main" };
const docs: TaskWorktree = { repo: "docs", branch: "miko/login-docs", base: "origin/main" };

function taskWith(branch: string, worktrees: TaskWorktree[]) {
  return taskFixture({
    branch,
    thread: {
      id: "t1",
      sessionId: "s1",
      summary: "",
      lastReply: "",
      startedBy: "bot",
      cleaned: false,
      worktrees,
    },
  });
}

describe("task branches", () => {
  it("lists the worktrees of the task's thread", () => {
    expect(taskBranches(taskWith("miko/fix-login", [login]))).toEqual([login]);
    expect(taskBranches(taskFixture({}))).toEqual([]);
  });

  it("drop the shared miko/ prefix from the branch name", () => {
    expect(branchName("miko/fix-login")).toBe("fix-login");
    expect(branchName("release/2.1")).toBe("release/2.1");
  });

  it("count only the worktrees on other branches than the task's", () => {
    expect(otherBranchesText(taskWith("miko/fix-login", [login]))).toBe("");
    expect(otherBranchesText(taskWith("miko/fix-login", [login, docs]))).toBe("+1");
    expect(otherBranchesText(taskWith("release/2.1", [login, docs]))).toBe("+2");
  });
});
