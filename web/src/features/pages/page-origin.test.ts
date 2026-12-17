import { describe, expect, it } from "vite-plus/test";

import type { ListedPage } from "~/features/pages/collect-pages";
import { pageOrigins, pageThreadId } from "~/features/pages/page-origin";
import { taskFixture } from "~/features/tasks/task-fixture";

function page(file: string, title: string | null): ListedPage {
  return { file, title, itemId: file, updatedAt: "2026-12-17T09:00:00Z" };
}

const thread = { sessionId: "s", summary: "", startedBy: "bot", cleaned: false };

describe("pageThreadId", () => {
  it("reads the thread a page was written in from its folder", () => {
    expect(pageThreadId("threads/t1/report.md")).toBe("t1");
    expect(pageThreadId("report.md")).toBeNull();
    expect(pageThreadId("threads/report.md")).toBeNull();
  });
});

describe("pageOrigins", () => {
  it("names the task of each page when two pages share a title", () => {
    const pages = [page("threads/t1/report.md", "Report"), page("threads/t2/report.md", "Report")];
    const tasks = [
      taskFixture({ id: "a", title: "Fix login", thread: { ...thread, id: "t1" } }),
      taskFixture({ id: "b", title: "Speed up build", thread: { ...thread, id: "t2" } }),
    ];

    const origins = pageOrigins(pages, tasks);

    expect(origins.get("threads/t1/report.md")).toBe("Fix login");
    expect(origins.get("threads/t2/report.md")).toBe("Speed up build");
  });

  it("names no task when the title is unique", () => {
    const pages = [page("threads/t1/report.md", "Report"), page("notes.md", "Notes")];
    const tasks = [taskFixture({ title: "Fix login", thread: { ...thread, id: "t1" } })];

    expect(pageOrigins(pages, tasks).size).toBe(0);
  });
});
