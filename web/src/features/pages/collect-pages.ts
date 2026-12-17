import type { Item } from "~/api/types";
import { pageDirectives } from "~/features/pages/page-directives";

export interface ListedPage {
  readonly file: string;
  readonly title: string | null;
  readonly itemId: string;
  readonly updatedAt: string;
}

export function collectPages(items: readonly Item[]): ListedPage[] {
  const seen = new Set<string>();
  const pages: ListedPage[] = [];
  for (let index = items.length - 1; index >= 0; index -= 1) {
    const item = items[index];
    if (item === undefined || item.kind !== "message" || item.role !== "assistant") continue;
    for (const page of pageDirectives(item.text).toReversed()) {
      if (seen.has(page.file)) continue;
      seen.add(page.file);
      pages.push({ ...page, itemId: item.id, updatedAt: item.updatedAt });
    }
  }
  return pages;
}

export function samePages(first: readonly ListedPage[], second: readonly ListedPage[]): boolean {
  if (first === second) return true;
  if (first.length !== second.length) return false;
  return first.every((page, index) => {
    const other = second[index];
    return (
      other !== undefined &&
      page.file === other.file &&
      page.title === other.title &&
      page.itemId === other.itemId &&
      page.updatedAt === other.updatedAt
    );
  });
}

export interface PageView {
  readonly version: string;
  readonly latestItemOf: ReadonlyMap<string, string>;
}

export function pageView(items: readonly Item[], version: string): PageView {
  return {
    version,
    latestItemOf: new Map(collectPages(items).map((page) => [page.file, page.itemId])),
  };
}

export function isShownAgainLater(view: PageView, file: string, itemId: string): boolean {
  const latest = view.latestItemOf.get(file);
  return latest !== undefined && latest !== itemId;
}
