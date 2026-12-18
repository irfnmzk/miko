import type { ListedPage } from "~/features/pages/collect-pages";
import { pageSource, pageTitle } from "~/features/pages/page-source";

export function listedPageTitle(page: ListedPage): string {
  return pageTitle(page, pageSource(page.file));
}
