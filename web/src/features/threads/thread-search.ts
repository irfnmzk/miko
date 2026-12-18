export interface ThreadSearch {
  from?: "main";
  full?: true;
}

export interface BotChatSearch {
  thread?: string;
  draft?: string;
}

export interface GroupChatSearch {
  bot?: string;
  thread?: string;
}

export const newTaskDraft = "new";

export function groupChatSearch(search: Record<string, unknown>): GroupChatSearch {
  const bot = nonEmptyText(search.bot);
  const thread = nonEmptyText(search.thread);
  return bot === undefined || thread === undefined ? {} : { bot, thread };
}

export function threadSearch(search: Record<string, unknown>): ThreadSearch {
  const parsed: ThreadSearch = {};
  if (search.from === "main") parsed.from = "main";
  if (search.full === true || search.full === "true") parsed.full = true;
  return parsed;
}

function nonEmptyText(value: unknown): string | undefined {
  return typeof value === "string" && value !== "" ? value : undefined;
}

export function botChatSearch(search: Record<string, unknown>): BotChatSearch {
  const thread = nonEmptyText(search.thread);
  if (thread !== undefined) return { thread };
  const draft = nonEmptyText(search.draft);
  return draft === undefined ? {} : { draft };
}

export function mobileBackBotId(
  params: { botId?: string; threadId?: string },
  search: { from?: string },
): string | null {
  if (params.threadId === undefined || params.botId === undefined) return null;
  return search.from === "main" ? params.botId : null;
}

export function openThreadId(
  params: { threadId?: string },
  search: { thread?: string },
): string | null {
  return params.threadId ?? search.thread ?? null;
}
