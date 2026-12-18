import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";
import { taskPreview } from "~/features/tasks/task-previews";

function threadWith(summary: string) {
  return {
    id: "t1",
    sessionId: "s1",
    summary,
    lastReply: "",
    startedBy: "",
    cleaned: false,
    worktrees: [],
  };
}

describe("taskPreview", () => {
  it("shows the first page of a ready task's last reply from its own chat", () => {
    const task = taskFixture({
      state: "review",
      thread: threadWith('Done.\n\n::miko-page{file="threads/t1/life.html" title="Life"}'),
    });

    expect(taskPreview(task)).toEqual({
      sessionId: "s1",
      page: { file: "threads/t1/life.html", title: "Life" },
    });
  });

  it("shows nothing while the task is still working", () => {
    const task = taskFixture({
      state: "working",
      thread: threadWith('::miko-page{file="threads/t1/life.html"}'),
    });

    expect(taskPreview(task)).toBeNull();
  });
});
