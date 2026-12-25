import { describe, expect, it } from "vite-plus/test";

import { latestTaskRunner } from "@/ui/latest-task";

function heldTask(name: string, started: string[]) {
  const finishers: (() => void)[] = [];
  const done = new Promise<void>((resolve) => {
    finishers.push(resolve);
  });
  const task = () => {
    started.push(name);
    return done;
  };
  return { task, finish: () => finishers.forEach((finish) => finish()) };
}

describe("latest task", () => {
  it("runs one task at a time and skips to the newest", async () => {
    const run = latestTaskRunner();
    const started: string[] = [];
    const first = heldTask("first", started);
    const second = heldTask("second", started);
    const third = heldTask("third", started);

    const settled = run(first.task);
    expect(await run(second.task)).toBe(false);
    expect(await run(third.task)).toBe(false);
    expect(started).toEqual(["first"]);

    first.finish();
    third.finish();
    expect(await settled).toBe(true);
    expect(started).toEqual(["first", "third"]);
  });

  it("runs again after a task fails", async () => {
    const run = latestTaskRunner();
    await expect(run(() => Promise.reject(new Error("offline")))).rejects.toThrow("offline");
    expect(await run(() => Promise.resolve())).toBe(true);
  });
});
