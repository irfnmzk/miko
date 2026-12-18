import { describe, expect, it } from "vite-plus/test";

import type { BotPageView } from "~/features/pages/bot-page-view";
import type { ListedPage } from "~/features/pages/collect-pages";
import { matchingPages } from "~/features/pages/page-list";
import { itemsOnScreen, itemsPerScreen, screenCount, screenRange } from "~/lib/screens";

function page(file: string, title: string | null): ListedPage {
  return { file, title, itemId: file, updatedAt: "2026-12-17T09:00:00Z" };
}

function view(file: string, title: string | null, origin = ""): BotPageView {
  return { key: file, page: page(file, title), sessionId: "s", origin };
}

function manyPages(count: number): ListedPage[] {
  return Array.from({ length: count }, (_, index) => page(`page-${index}.md`, `Page ${index}`));
}

describe("matchingPages", () => {
  const views = [
    view("sales-chart.html", "Sales by month"),
    view("threads/t1/report.md", "Report", "Fix login"),
    view("cat.png", null),
  ];

  it("keeps every page when the search is empty", () => {
    expect(matchingPages(views, "  ")).toHaveLength(3);
  });

  it("finds pages by every word of the search in title, file or task, ignoring case", () => {
    expect(matchingPages(views, "sales MONTH").map((each) => each.page.file)).toEqual([
      "sales-chart.html",
    ]);
    expect(matchingPages(views, "login").map((each) => each.page.file)).toEqual([
      "threads/t1/report.md",
    ]);
    expect(matchingPages(views, "cat.png")).toHaveLength(1);
    expect(matchingPages(views, "sales login")).toHaveLength(0);
  });
});

describe("screens of pages", () => {
  it("splits 200 pages into screens of 20 and says which ones are shown", () => {
    const pages = manyPages(200);

    expect(screenCount(pages.length)).toBe(10);
    expect(itemsOnScreen(pages, 9).map((each) => each.file)[0]).toBe("page-180.md");
    expect(itemsOnScreen(pages, 9)).toHaveLength(itemsPerScreen);
    expect(screenRange(pages.length, 0)).toBe("1–20 of 200");
    expect(screenRange(45, 2)).toBe("41–45 of 45");
  });

  it("always has one screen, even with no pages", () => {
    expect(screenCount(0)).toBe(1);
    expect(screenRange(0, 0)).toBe("0");
  });
});
