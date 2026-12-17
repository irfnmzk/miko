import { describe, expect, it } from "vite-plus/test";

import { matchingTasks, sortedTasks, type TaskFilter } from "~/features/tasks/task-list";
import { taskFixture } from "~/features/tasks/task-fixture";

const tasks = [
  taskFixture({ id: "done", title: "Old report", state: "done" }),
  taskFixture({ id: "todo", title: "Renew domain", notes: "billing at Namecheap", state: "todo" }),
  taskFixture({ id: "needs", title: "Fix login redirect", state: "needs_you" }),
  taskFixture({ id: "dropped", title: "Try Jira", state: "dropped" }),
];

function ids(filter: TaskFilter): string[] {
  return matchingTasks(tasks, filter, "").map((task) => task.id);
}

describe("sortedTasks", () => {
  it("puts open tasks first, needing you on top, then finished ones", () => {
    expect(sortedTasks(tasks).map((task) => task.id)).toEqual(["needs", "todo", "done", "dropped"]);
  });
});

describe("matchingTasks", () => {
  it("filters by open, needs you, done or all", () => {
    expect(ids("open")).toEqual(["needs", "todo"]);
    expect(ids("needs_you")).toEqual(["needs"]);
    expect(ids("done")).toEqual(["done", "dropped"]);
    expect(ids("all")).toHaveLength(4);
  });

  it("searches every word in the title and notes within the filter", () => {
    expect(matchingTasks(tasks, "all", "namecheap").map((task) => task.id)).toEqual(["todo"]);
    expect(matchingTasks(tasks, "open", "report")).toEqual([]);
    expect(matchingTasks(tasks, "all", "LOGIN fix").map((task) => task.id)).toEqual(["needs"]);
  });
});
