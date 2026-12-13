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
