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
import { statusLookOf } from "~/features/tasks/status-look";
import { taskFixture } from "~/features/tasks/task-fixture";

describe("statusLookOf", () => {
  it("gives every state its own symbol, so none depends on colour alone", () => {
    const states = [TaskNeedsYou, TaskReview, TaskWorking, TaskBlocked, TaskDone, TaskDropped];
    const badges = states.map((state) => statusLookOf(taskFixture({ state })).badge);
    expect(new Set(badges).size).toBe(states.length);
    expect(badges).not.toContain(null);
  });

  it("colours only the states that need the user", () => {
    expect(statusLookOf(taskFixture({ state: TaskNeedsYou })).tone).toBe("needs");
    expect(statusLookOf(taskFixture({ state: TaskReview })).tone).toBe("ready");
  });

  it("draws a to-do task as an outline with no badge", () => {
    expect(statusLookOf(taskFixture({ state: TaskTodo }))).toEqual({
      tone: "todo",
      face: "waiting",
      badge: null,
    });
  });
});
