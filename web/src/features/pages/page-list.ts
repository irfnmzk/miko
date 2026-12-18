import type { BotPageView } from "~/features/pages/bot-page-view";
import { listedPageTitle } from "~/features/pages/page-origin";
import { containsAll, searchWords } from "~/lib/search";

export function matchingPages(views: readonly BotPageView[], query: string): BotPageView[] {
  const words = searchWords(query);
  if (words.length === 0) return [...views];
  return views.filter((view) =>
    containsAll([listedPageTitle(view.page), view.page.file, view.origin], words),
  );
}
