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

import {
  completionUndoAccessibilityLabel,
  taskCompletionAction,
} from "@/tasks/task-completion-actions";

describe("taskCompletionAction", () => {
  it("offers completion only for Ready tasks and reopening only for Done tasks", () => {
    expect(taskCompletionAction(taskFixture({ state: TaskReview }))).toBe("done");
    expect(taskCompletionAction(taskFixture({ state: TaskDone }))).toBe("not-done");
  });

  it.each([TaskTodo, TaskWorking, TaskNeedsYou, TaskBlocked, TaskDropped])(
    "does not offer completion for %s tasks",
    (state) => {
      expect(taskCompletionAction(taskFixture({ state }))).toBeNull();
    },
  );

  it("names Undo with the completed task title", () => {
    expect(completionUndoAccessibilityLabel(taskFixture({ title: "Publish the app" }))).toBe(
      "Undo marking Publish the app as finished",
    );
  });
});
