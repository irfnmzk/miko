import type { Task } from "~/api/types";
import type { ListedPage } from "~/features/pages/collect-pages";
import { pageSource, pageTitle } from "~/features/pages/page-source";

export function listedPageTitle(page: ListedPage): string {
  return pageTitle(page, pageSource(page.file));
}

export function pageThreadId(file: string): string | null {
  const segments = file.split("/").filter((segment) => segment !== "" && segment !== ".");
  if (segments.length < 3 || segments[0] !== "threads") return null;
  return segments[1] ?? null;
}

function sharedTitles(pages: readonly ListedPage[]): Set<string> {
  const seen = new Set<string>();
  const shared = new Set<string>();
  for (const page of pages) {
    const title = listedPageTitle(page);
    if (seen.has(title)) shared.add(title);
    seen.add(title);
  }
  return shared;
}

export function pageOrigins(
  pages: readonly ListedPage[],
  tasks: readonly Task[],
): Map<string, string> {
  const shared = sharedTitles(pages);
  const origins = new Map<string, string>();
  for (const page of pages) {
    if (!shared.has(listedPageTitle(page))) continue;
    const threadId = pageThreadId(page.file);
    const task = tasks.find((each) => threadId !== null && each.thread?.id === threadId);
    if (task !== undefined) origins.set(page.file, task.title);
  }
  return origins;
}
