import type { Task } from "~/api/types";

export function taskFixture(change: Partial<Task> = {}): Task {
  return {
    id: "task",
    botId: "dev",
    groupId: "",
    groupName: "",
    title: "Fix login redirect",
    notes: "",
    summary: "",
    branch: "",
    state: "todo",
    createdAt: "2026-12-17T09:00:00Z",
    updatedAt: "2026-12-17T09:00:00Z",
    ...change,
  };
}
