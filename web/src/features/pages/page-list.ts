import type { ListedPage } from "~/features/pages/collect-pages";
import { listedPageTitle } from "~/features/pages/page-origin";
import { containsAll, searchWords } from "~/lib/search";

export function matchingPages(
  pages: readonly ListedPage[],
  origins: ReadonlyMap<string, string>,
  query: string,
): ListedPage[] {
  const words = searchWords(query);
  if (words.length === 0) return [...pages];
  return pages.filter((page) =>
    containsAll([listedPageTitle(page), page.file, origins.get(page.file) ?? ""], words),
  );
}
