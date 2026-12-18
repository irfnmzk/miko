import { describe, expect, it } from "vite-plus/test";

import { taskFixture } from "~/features/tasks/task-fixture";
import { taskLineState } from "~/features/tasks/task-line-state";

function readyTask(lastReply: string) {
  return taskFixture({
    state: "review",
    thread: {
      id: "t1",
      sessionId: "s1",
      summary: "",
      lastReply,
      startedBy: "",
      cleaned: false,
      worktrees: [],
    },
  });
}

describe("taskLineState", () => {
  it("says New replies for a ready task with replies the viewer has not opened", () => {
    expect(taskLineState(readyTask("2026-12-18T10:00:00Z"), undefined).label).toBe("New replies");
    expect(taskLineState(readyTask("2026-12-18T10:00:00Z"), "2026-12-18T09:00:00Z").label).toBe(
      "New replies",
    );
  });

  it("says Ready once the viewer opened the task after its last reply", () => {
    expect(taskLineState(readyTask("2026-12-18T10:00:00Z"), "2026-12-18T10:05:00Z").label).toBe(
      "Ready",
    );
  });

  it("shows the plain state while the task works", () => {
    expect(taskLineState(taskFixture({ state: "working" }), undefined).label).toBe("Working");
  });
});
