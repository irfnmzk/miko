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
import { taskFixture } from "~/features/tasks/task-fixture";

import { taskOverflowActions } from "@/tasks/task-overflow-actions";

const thread = {
  id: "thread-1",
  sessionId: "session-1",
  summary: "",
  lastReply: "",
  startedBy: "",
  cleaned: false,
  worktrees: [],
};

describe("taskOverflowActions", () => {
  it.each([
    [TaskTodo, []],
    [TaskWorking, []],
    [TaskNeedsYou, []],
    [TaskReview, ["mark-done"]],
    [TaskBlocked, []],
    [TaskDone, ["reopen"]],
    [TaskDropped, []],
  ] as const)("lists the approved actions for %s tasks without a thread", (state, expected) => {
    expect(taskOverflowActions(taskFixture({ state, thread: undefined }))).toEqual(expected);
  });

  it.each([
    [TaskTodo, ["open-thread"]],
    [TaskWorking, ["open-thread"]],
    [TaskNeedsYou, ["open-thread"]],
    [TaskReview, ["open-thread", "mark-done"]],
    [TaskBlocked, ["open-thread"]],
    [TaskDone, ["open-thread", "reopen"]],
    [TaskDropped, ["open-thread"]],
  ] as const)("puts Open thread first for %s tasks with a thread", (state, expected) => {
    expect(taskOverflowActions(taskFixture({ state, thread }))).toEqual(expected);
  });
});
