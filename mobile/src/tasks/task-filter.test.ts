import { describe, expect, it } from "vite-plus/test";

import {
  TaskBlocked,
  TaskDone,
  TaskDropped,
  TaskNeedsYou,
  TaskReview,
  TaskTodo,
  TaskWorking,
} from "~/api/types";
import type { Task } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { TaskListEntry } from "@/tasks/task-list-rows";
import { taskFilterGroups, taskFilters, taskMatchesFilter } from "@/tasks/task-filter";

function entry(task: Task): TaskListEntry {
  return {
    key: task.id,
    server: "https://tasks.test",
    botId: task.botId,
    bot: botFixture({ id: task.botId, name: "Miko" }),
    task,
    place: "Miko",
  };
}

describe("task filters", () => {
  it("lists the five native filter choices in order", () => {
    expect(taskFilters).toEqual([
      { value: "open", label: "Open" },
      { value: "needs_you", label: "Needs you" },
      { value: "review", label: "Ready" },
      { value: "closed", label: "Closed" },
      { value: "all", label: "All" },
    ]);
  });

  it.each([
    [TaskTodo, ["open", "all"]],
    [TaskWorking, ["open", "all"]],
    [TaskNeedsYou, ["open", "needs_you", "all"]],
    [TaskReview, ["open", "review", "all"]],
    [TaskBlocked, ["open", "all"]],
    [TaskDone, ["closed", "all"]],
    [TaskDropped, ["closed", "all"]],
  ] as const)("maps %s to the expected filters", (state, expected) => {
    const matches = taskFilters
      .map((filter) => filter.value)
      .filter((filter) => taskMatchesFilter(taskFixture({ state }), filter));

    expect(matches).toEqual(expected);
  });

  it("keeps Open and Done groups when All is selected", () => {
    const todo = entry(taskFixture({ id: "todo", state: TaskTodo }));
    const ready = entry(taskFixture({ id: "ready", state: TaskReview }));
    const done = entry(taskFixture({ id: "done", state: TaskDone }));
    const dropped = entry(taskFixture({ id: "dropped", state: TaskDropped }));

    expect(taskFilterGroups({ open: [todo, ready], settled: [done, dropped] }, "all")).toEqual([
      { title: "Open", entries: [todo, ready] },
      { title: "Done", entries: [done, dropped] },
    ]);
    expect(taskFilterGroups({ open: [todo, ready], settled: [done, dropped] }, "closed")).toEqual([
      { title: "Closed", entries: [done, dropped] },
    ]);
  });

  it("moves a task when its live status changes", () => {
    const ready = taskFixture({ id: "task", state: TaskReview });
    const done = taskFixture({ ...ready, state: TaskDone });

    expect(taskFilterGroups({ open: [entry(ready)], settled: [] }, "review")).toEqual([
      { title: "Ready", entries: [entry(ready)] },
    ]);
    expect(taskFilterGroups({ open: [], settled: [entry(done)] }, "review")).toEqual([]);
    expect(taskFilterGroups({ open: [], settled: [entry(done)] }, "closed")).toEqual([
      { title: "Closed", entries: [entry(done)] },
    ]);
  });
});
