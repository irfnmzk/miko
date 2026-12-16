export interface ThreadSearch {
  from?: "main";
}

export function threadSearch(search: Record<string, unknown>): ThreadSearch {
  return search.from === "main" ? { from: "main" } : {};
}

export function mobileBackBotId(
  params: { botId?: string; threadId?: string },
  search: { from?: string },
): string | null {
  if (params.threadId === undefined || params.botId === undefined) return null;
  return search.from === "main" ? params.botId : null;
}
