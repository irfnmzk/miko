import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { collectPages, isShownAgainLater, pageView } from "~/features/pages/collect-pages";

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
