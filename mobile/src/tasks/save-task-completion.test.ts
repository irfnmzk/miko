import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskDone, TaskNeedsYou, TaskTodo, TaskWorking } from "~/api/types";
import { taskFixture } from "~/features/tasks/task-fixture";

import { liveOf, replaceTasks } from "@/live/live-store";
import { markTaskDone, markTaskNotDone, reopenedTaskState } from "@/tasks/save-task-completion";

const connection = { server: "http://tasks.test", token: "secret" };

function deferredResponse() {
  let respond!: (response: Response) => void;
  const response = new Promise<Response>((resolve) => {
    respond = resolve;
  });
  return { response, respond };
}

function state() {
  return liveOf(connection.server).tasksByBot.bot?.[0]?.state;
}

afterEach(() => {
  vi.unstubAllGlobals();
  replaceTasks(connection.server, "bot", []);
});

describe("markTaskDone", () => {
  it("moves the task to Done before the server answers", async () => {
    const deferred = deferredResponse();
    const fetchCall = vi.fn(() => deferred.response);
    vi.stubGlobal("fetch", fetchCall);
    const task = taskFixture({ id: "task", botId: "bot", state: TaskNeedsYou });
    replaceTasks(connection.server, task.botId, [task]);

    const saving = markTaskDone(connection, task);

    expect(state()).toBe(TaskDone);
    deferred.respond(new Response(null, { status: 204 }));
    await saving;
    expect(fetchCall).toHaveBeenCalledWith(
      "http://tasks.test/api/tasks/task/finish",
      expect.objectContaining({ method: "POST" }),
    );
  });

  it("puts the task back when the completion request fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(null, { status: 500 })),
    );
    const task = taskFixture({ id: "task", botId: "bot", state: TaskNeedsYou });
    replaceTasks(connection.server, task.botId, [task]);

    await expect(markTaskDone(connection, task)).rejects.toThrow("500");

    expect(state()).toBe(TaskNeedsYou);
  });
});

describe("markTaskNotDone", () => {
  it("keeps the current Done state when Undo fails from a stale completion callback", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(null, { status: 500 })),
    );
    const completed = taskFixture({ id: "task", botId: "bot", state: TaskDone });
    const stale = taskFixture({ id: "task", botId: "bot", state: TaskNeedsYou });
    replaceTasks(connection.server, "bot", [completed]);

    await expect(markTaskNotDone(connection, stale)).rejects.toThrow("500");

    expect(state()).toBe(TaskDone);
  });

  it("restores a thread task to working and an unstarted task to to do", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(null, { status: 204 })),
    );
    const threadTask = taskFixture({
      id: "thread",
      botId: "bot",
      state: TaskDone,
      thread: {
        id: "thread-1",
        sessionId: "session-1",
        summary: "",
        lastReply: "",
        startedBy: "",
        cleaned: false,
        worktrees: [],
      },
    });
    const draftTask = taskFixture({ id: "draft", botId: "bot", state: TaskDone });
    replaceTasks(connection.server, "bot", [threadTask, draftTask]);

    await markTaskNotDone(connection, threadTask);

    expect(state()).toBe(TaskWorking);
    expect(reopenedTaskState(draftTask)).toBe(TaskTodo);
  });
});
