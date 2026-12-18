import type { BotPage } from "~/api/types";
import type { ListedPage } from "~/features/pages/collect-pages";

export interface BotPageView {
  readonly key: string;
  readonly page: ListedPage;
  readonly sessionId: string;
  readonly origin: string;
}

export function botPageViews(pages: readonly BotPage[]): BotPageView[] {
  return pages.map((page) => ({
    key: `${page.sessionId}:${page.file}`,
    page: {
      file: page.file,
      title: page.title || null,
      itemId: page.sessionId,
      updatedAt: page.shownAt,
    },
    sessionId: page.sessionId,
    origin: page.taskTitle,
  }));
}
