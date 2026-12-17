import { describe, expect, it } from "vite-plus/test";

import type { ListedPage } from "~/features/pages/collect-pages";
import { matchingPages } from "~/features/pages/page-list";
import { itemsOnScreen, itemsPerScreen, screenCount, screenRange } from "~/lib/screens";

function page(file: string, title: string | null): ListedPage {
  return { file, title, itemId: file, updatedAt: "2026-12-17T09:00:00Z" };
}

function manyPages(count: number): ListedPage[] {
  return Array.from({ length: count }, (_, index) => page(`page-${index}.md`, `Page ${index}`));
}

describe("matchingPages", () => {
  const pages = [
    page("sales-chart.html", "Sales by month"),
    page("threads/t1/report.md", "Report"),
    page("cat.png", null),
  ];

  it("keeps every page when the search is empty", () => {
    expect(matchingPages(pages, new Map(), "  ")).toHaveLength(3);
  });

  it("finds pages by every word of the search in title, file or task, ignoring case", () => {
    const origins = new Map([["threads/t1/report.md", "Fix login"]]);

    expect(matchingPages(pages, origins, "sales MONTH").map((each) => each.file)).toEqual([
      "sales-chart.html",
    ]);
    expect(matchingPages(pages, origins, "login").map((each) => each.file)).toEqual([
      "threads/t1/report.md",
    ]);
    expect(matchingPages(pages, origins, "cat.png")).toHaveLength(1);
    expect(matchingPages(pages, origins, "sales login")).toHaveLength(0);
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
