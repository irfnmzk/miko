import { describe, expect, it } from "vite-plus/test";

import { TaskDone, TaskTodo } from "~/api/types";
import { findTask, taskIdOfHref, taskLinkTarget } from "~/features/tasks/task-link";
import { taskFixture } from "~/features/tasks/task-fixture";

describe("task links", () => {
  it("reads the task id from a task: link and nothing else", () => {
    expect(taskIdOfHref("task:a2bb98d0")).toBe("a2bb98d0");
    expect(taskIdOfHref("https://example.com")).toBeNull();
    expect(taskIdOfHref("task:../x")).toBeNull();
    expect(taskIdOfHref(undefined)).toBeNull();
  });

  it("finds a task in any bot's list", () => {
    const task = taskFixture({ id: "a2bb98d0", botId: "writer" });
    expect(findTask({ helper: [], writer: [task] }, "a2bb98d0")).toBe(task);
    expect(findTask({ writer: [task] }, "missing")).toBeNull();
  });

  it("opens the thread, the draft of an open task, or nothing", () => {
    const threaded = taskFixture({
      id: "t1",
      botId: "writer",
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
    expect(taskLinkTarget(threaded)).toEqual({ kind: "thread", botId: "writer", threadId: "th1" });
    expect(taskLinkTarget(taskFixture({ id: "t2", botId: "writer", state: TaskTodo }))).toEqual({
      kind: "draft",
      botId: "writer",
      taskId: "t2",
    });
    expect(taskLinkTarget(taskFixture({ id: "t3", state: TaskDone }))).toEqual({ kind: "none" });
    expect(taskLinkTarget(taskFixture({ id: "t4", botId: "", groupId: "g1" }))).toEqual({
      kind: "none",
    });
    expect(taskLinkTarget(null)).toEqual({ kind: "none" });
  });
});
