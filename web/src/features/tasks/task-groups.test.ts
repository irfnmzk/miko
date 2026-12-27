import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";
import { settledCount, taskDetailLine, taskGroups } from "~/features/tasks/task-groups";

describe("taskGroups", () => {
  it("puts what needs the user first and leaves out finished tasks", () => {
    const tasks = [
      taskFixture({ id: "todo", state: "todo" }),
      taskFixture({ id: "done", state: "done" }),
      taskFixture({ id: "ready", state: "review" }),
      taskFixture({ id: "blocked", state: "blocked" }),
      taskFixture({ id: "working", state: "working" }),
      taskFixture({ id: "needs", state: "needs_you" }),
    ];

    const groups = taskGroups(tasks);

    expect(groups.map((group) => group.label)).toEqual([
      "Needs you",
      "Ready",
      "Working",
      "To do",
      "Blocked",
    ]);
    expect(groups[0]?.tasks.map((task) => task.id)).toEqual(["needs"]);
    expect(groups.at(-1)?.tasks.map((task) => task.id)).toEqual(["blocked"]);
    expect(settledCount(tasks)).toBe(1);
  });

  it("shows the newest task first within a group", () => {
    const tasks = [
      taskFixture({ id: "old", state: "review", updatedAt: "2026-12-17T09:00:00Z" }),
      taskFixture({ id: "new", state: "review", updatedAt: "2026-12-18T09:00:00Z" }),
    ];

    expect(taskGroups(tasks)[0]?.tasks.map((task) => task.id)).toEqual(["new", "old"]);
  });
});

describe("taskDetailLine", () => {
  it("uses the first line of the summary as plain text", () => {
    const task = taskFixture({
      thread: {
        id: "t",
        sessionId: "s",
        summary: "\n**Done.** [Pricing](task:abc) is ready\nmore",
        lastReply: "",
        startedBy: "",
        cleaned: false,
        worktrees: [],
      },
    });

    expect(taskDetailLine(task)).toBe("Done. Pricing is ready");
  });

  it("drops list markers", () => {
    expect(taskDetailLine(taskFixture({ notes: "1. Compare five apps" }))).toBe(
      "Compare five apps",
    );
  });

  it("prefers the summary the bot set", () => {
    const task = taskFixture({
      summary: "Built a playable page",
      notes: "Make a game",
      thread: {
        id: "t",
        sessionId: "s",
        summary: "Last reply",
        lastReply: "",
        startedBy: "",
        cleaned: false,
        worktrees: [],
      },
    });

    expect(taskDetailLine(task)).toBe("Built a playable page");
  });

  it("falls back to the notes", () => {
    expect(taskDetailLine(taskFixture({ notes: "Compare five apps" }))).toBe("Compare five apps");
  });
});
