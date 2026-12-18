import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { arrangeTaskLines } from "~/features/chat/place-task-lines";

function placed(items: Item[]): string[] {
  return arrangeTaskLines(items).items.map((item) => item.id);
}

function message(id: string, text: string, botId = ""): Item {
  return {
    id,
    sessionId: "g",
    kind: "message",
    role: "assistant",
    text,
    botId,
    createdAt: "2026-12-18T10:00:00Z",
    updatedAt: "2026-12-18T10:00:00Z",
  };
}

function line(id: string, taskId: string, botId: string): Item {
  return {
    ...message(id, "", ""),
    thread: { id: `thread-${taskId}`, taskId, botId, title: "Task", event: "started" },
  };
}

describe("arrangeTaskLines", () => {
  it("attaches each task's line to the first message of its bot that links the task", () => {
    const items = [
      message("m1", "Aku pegang [Review](task:t2).", "mordor"),
      message("d1", "Siap, aku mulai [Game](task:t1).", "depoo"),
      line("l1", "t1", "depoo"),
      line("l2", "t2", "mordor"),
    ];
    const arranged = arrangeTaskLines(items);

    expect(arranged.items.map((item) => item.id)).toEqual(["m1", "d1"]);
    expect(arranged.attached.get("m1")?.map((item) => item.id)).toEqual(["l2"]);
    expect(arranged.attached.get("d1")?.map((item) => item.id)).toEqual(["l1"]);
  });

  it("finds the message by the task's title for lines saved without a task id", () => {
    const old = {
      ...line("l1", "", "depoo"),
      thread: { id: "x", botId: "depoo", title: "Game", event: "started" },
    } as Item;
    const items = [message("d1", "Siap, [Game](task:t1).", ""), old];
    const arranged = arrangeTaskLines(items);

    expect(arranged.items.map((item) => item.id)).toEqual(["d1"]);
    expect(arranged.attached.get("d1")?.map((item) => item.id)).toEqual(["l1"]);
  });

  it("leaves a line where it is when no message of its bot links the task", () => {
    const items = [
      message("u", "Someone else names [Game](task:t1).", "other"),
      line("l1", "t1", "depoo"),
    ];

    expect(placed(items)).toEqual(["u", "l1"]);
  });
});
