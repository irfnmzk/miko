import { describe, expect, it } from "vite-plus/test";

import { matchingTasks, sortedTasks, type TaskFilter } from "~/features/tasks/task-list";
import { taskFixture } from "~/features/tasks/task-fixture";

const tasks = [
  taskFixture({ id: "done", title: "Old report", state: "done" }),
  taskFixture({ id: "todo", title: "Renew domain", notes: "billing at Namecheap", state: "todo" }),
  taskFixture({ id: "needs", title: "Fix login redirect", state: "needs_you" }),
  taskFixture({ id: "dropped", title: "Try Jira", state: "dropped" }),
  taskFixture({ id: "ready", title: "Windah research", state: "review" }),
];

function ids(filter: TaskFilter): string[] {
  return matchingTasks(tasks, filter, "").map((task) => task.id);
}

describe("sortedTasks", () => {
  it("puts open tasks first, needing you on top, then ready ones, then closed ones", () => {
    expect(sortedTasks(tasks).map((task) => task.id)).toEqual([
      "needs",
      "ready",
      "todo",
      "done",
      "dropped",
    ]);
  });
});

describe("matchingTasks", () => {
  it("filters by open, needs you, ready, closed or all", () => {
    expect(ids("open")).toEqual(["needs", "ready", "todo"]);
    expect(ids("needs_you")).toEqual(["needs"]);
    expect(ids("review")).toEqual(["ready"]);
    expect(ids("closed")).toEqual(["done", "dropped"]);
    expect(ids("all")).toHaveLength(5);
  });

  it("searches every word in the title and notes within the filter", () => {
    expect(matchingTasks(tasks, "all", "namecheap").map((task) => task.id)).toEqual(["todo"]);
    expect(matchingTasks(tasks, "open", "report")).toEqual([]);
    expect(matchingTasks(tasks, "all", "LOGIN fix").map((task) => task.id)).toEqual(["needs"]);
  });
});
