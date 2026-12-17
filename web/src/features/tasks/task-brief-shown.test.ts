import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { taskBriefShown } from "~/features/tasks/task-brief-shown";

function item(fields: Partial<Item>): Item {
  return {
    id: "i",
    sessionId: "s",
    kind: "message",
    role: "user",
    text: "",
    createdAt: "",
    updatedAt: "",
    ...fields,
  };
}

describe("taskBriefShown", () => {
  it("shows the task at the top of a thread the user opened", () => {
    expect(taskBriefShown([])).toBe(true);
    expect(taskBriefShown([item({ text: "start" })])).toBe(true);
  });

  it("leaves it out when the thread opens with the main chat's request", () => {
    const request = item({ thread: { id: "t", botId: "b", title: "Fix", event: "request" } });
    expect(taskBriefShown([request])).toBe(false);
  });
});
