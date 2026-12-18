import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";
import {
  isWaitingOnYou,
  openTasks,
  settledTasks,
  taskStateLabel,
  opensThreadOnClick,
  sidebarThreadTasks,
  waitingLabel,
} from "~/features/tasks/task-state";

describe("taskStateLabel", () => {
  it("names each state in one plain word or two", () => {
    expect(taskStateLabel(taskFixture({ state: "needs_you" }))).toBe("Needs you");
    expect(taskStateLabel(taskFixture({ state: "working" }))).toBe("Working");
    expect(taskStateLabel(taskFixture({ state: "todo" }))).toBe("To do");
    expect(taskStateLabel(taskFixture({ state: "blocked" }))).toBe("Blocked");
    expect(taskStateLabel(taskFixture({ state: "review" }))).toBe("Ready");
  });
});

describe("openTasks", () => {
  it("puts tasks that need you first, then working, to do and blocked ones", () => {
    const tasks = [
      taskFixture({ id: "blocked", state: "blocked" }),
      taskFixture({ id: "todo", state: "todo" }),
      taskFixture({ id: "done", state: "done" }),
      taskFixture({ id: "working", state: "working" }),
      taskFixture({ id: "needs", state: "needs_you" }),
    ];

    expect(openTasks(tasks).map((task) => task.id)).toEqual([
      "needs",
      "working",
      "todo",
      "blocked",
    ]);
  });

  it("keeps the newest first within one state", () => {
    const tasks = [taskFixture({ id: "newer" }), taskFixture({ id: "older" })];

    expect(openTasks(tasks).map((task) => task.id)).toEqual(["newer", "older"]);
  });
});

describe("settledTasks", () => {
  it("keeps only done and dropped tasks", () => {
    const tasks = [
      taskFixture({ id: "a", state: "done" }),
      taskFixture({ id: "b", state: "dropped" }),
      taskFixture({ id: "c", state: "working" }),
    ];

    expect(settledTasks(tasks).map((task) => task.id)).toEqual(["a", "b"]);
  });
});

function threadOf(id: string) {
  return {
    id,
    sessionId: id,
    summary: "",
    lastReply: "",
    startedBy: "bot",
    cleaned: false,
    worktrees: [],
  };
}

describe("sidebarThreadTasks", () => {
  const tasks = [
    taskFixture({ id: "a", state: "needs_you", thread: threadOf("t1") }),
    taskFixture({ id: "b", state: "needs_you" }),
    taskFixture({ id: "c", state: "working", thread: threadOf("t2") }),
    taskFixture({ id: "d", state: "done", thread: threadOf("t3") }),
    taskFixture({ id: "e", state: "todo", thread: threadOf("t4") }),
  ];

  it("keeps every open task with a thread, working or not", () => {
    expect(sidebarThreadTasks(tasks, null).map((task) => task.id)).toEqual(["a", "c"]);
  });

  it("leaves out to do tasks, even the open one", () => {
    expect(sidebarThreadTasks(tasks, "t4").map((task) => task.id)).toEqual(["a", "c"]);
  });

  it("keeps the open thread even after its task is done", () => {
    expect(sidebarThreadTasks(tasks, "t3").map((task) => task.id)).toEqual(["a", "c", "d"]);
  });
});

describe("isWaitingOnYou", () => {
  it("is true only when the task needs you and nothing runs", () => {
    expect(isWaitingOnYou(taskFixture({ state: "needs_you" }), false)).toBe(true);
    expect(isWaitingOnYou(taskFixture({ state: "needs_you" }), true)).toBe(false);
    expect(isWaitingOnYou(taskFixture({ state: "todo" }), false)).toBe(false);
  });

  it("waits on the user to review a ready task, labelled for review", () => {
    const ready = taskFixture({ state: "review" });
    expect(isWaitingOnYou(ready, false)).toBe(true);
    expect(waitingLabel(ready)).toBe("Ready to review");
    expect(waitingLabel(taskFixture({ state: "needs_you" }))).toBe("Waiting on you");
  });
});

describe("opensThreadOnClick", () => {
  it("opens a thread only for a todo task that has none", () => {
    expect(opensThreadOnClick(taskFixture({ state: "todo" }))).toBe(true);
    expect(opensThreadOnClick(taskFixture({ state: "working" }))).toBe(false);
    expect(opensThreadOnClick(taskFixture({ state: "todo", thread: threadOf("t1") }))).toBe(false);
  });
});
