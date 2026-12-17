import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import {
  collectPages,
  isShownAgainLater,
  pageView,
  samePages,
} from "~/features/pages/collect-pages";

function message(id: string, role: string, text: string): Item {
  return {
    id,
    sessionId: "s1",
    kind: "message",
    role,
    text,
    createdAt: id,
    updatedAt: id,
  };
}

describe("collectPages", () => {
  it("lists pages newest first, once per file", () => {
    const items = [
      message("1", "assistant", '::miko-page{file="a.html" title="Old A"}'),
      message("2", "user", '::miko-page{file="user.html"}'),
      message(
        "3",
        "assistant",
        '::miko-page{file="b.html"}\n::miko-page{file="a.html" title="New A"}',
      ),
    ];
    expect(collectPages(items).map((page) => [page.file, page.title, page.itemId])).toEqual([
      ["a.html", "New A", "3"],
      ["b.html", null, "3"],
    ]);
  });
});

describe("pages shown again later", () => {
  it("collapses every earlier showing of a page and keeps the newest", () => {
    const first = message("a", "assistant", '::miko-page{file="snake.html"}');
    const second = message("b", "assistant", '::miko-page{file="snake.html"}');
    const other = message("c", "assistant", '::miko-page{file="chart.html"}');
    const view = pageView([first, second, other], "1");
    expect(isShownAgainLater(view, "snake.html", "a")).toBe(true);
    expect(isShownAgainLater(view, "snake.html", "b")).toBe(false);
    expect(isShownAgainLater(view, "chart.html", "c")).toBe(false);
  });
});

describe("samePages", () => {
  const page = { file: "a.md", title: "A", itemId: "m1", updatedAt: "t1" };

  it("treats rebuilt lists with the same pages as the same", () => {
    expect(samePages([page], [{ ...page }])).toBe(true);
  });

  it("sees a new, retitled or newer page as a change", () => {
    expect(samePages([page], [page, { ...page, file: "b.md" }])).toBe(false);
    expect(samePages([page], [{ ...page, title: "B" }])).toBe(false);
    expect(samePages([page], [{ ...page, updatedAt: "t2" }])).toBe(false);
  });
});
