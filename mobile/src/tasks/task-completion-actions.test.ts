import { describe, expect, it } from "vite-plus/test";

import { TaskDone, TaskDropped, TaskNeedsYou } from "~/api/types";
import { taskFixture } from "~/features/tasks/task-fixture";

import {
  completionUndoAccessibilityLabel,
  taskCompletionAction,
} from "@/tasks/task-completion-actions";

describe("taskCompletionAction", () => {
  it("completes open tasks and reopens only completed tasks", () => {
    expect(taskCompletionAction(taskFixture({ state: TaskNeedsYou }))).toBe("done");
    expect(taskCompletionAction(taskFixture({ state: TaskDone }))).toBe("not-done");
  });

  it("names Undo with the completed task title", () => {
    expect(completionUndoAccessibilityLabel(taskFixture({ title: "Publish the app" }))).toBe(
      "Undo marking Publish the app as done",
    );
  });

  it("does not offer an action for dropped tasks", () => {
    expect(taskCompletionAction(taskFixture({ state: TaskDropped }))).toBeNull();
  });
});
