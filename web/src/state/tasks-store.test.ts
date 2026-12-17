import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";
import { withTask } from "~/state/tasks-store";

describe("withTask", () => {
  it("puts a new or changed task first and keeps the rest once", () => {
    const tasks = [taskFixture({ id: "a" }), taskFixture({ id: "b" })];

    expect(
      withTask(tasks, taskFixture({ id: "b", title: "Changed" })).map((task) => task.title)[0],
    ).toBe("Changed");
    expect(withTask(tasks, taskFixture({ id: "c" })).map((task) => task.id)).toEqual([
      "c",
      "a",
      "b",
    ]);
  });
});
