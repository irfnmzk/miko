import type { Bot, Section } from "~/api/types";

export type ChatEntry = { kind: "bot"; bot: Bot };

export interface SectionPart {
  section: Section;
  entries: ChatEntry[];
}

export interface ChatList {
  pinned: ChatEntry[];
  sections: SectionPart[];
  other: ChatEntry[];
}

export interface ChatFilter {
  query: string;
  tag: string;
}

export const allTags = "";

export function entryId(entry: ChatEntry): string {
  return `bot:${entry.bot.id}`;
}

function inSavedOrder(left: ChatEntry, right: ChatEntry): number {
  const byPosition = left.bot.position - right.bot.position;
  if (byPosition !== 0) return byPosition;
  return Date.parse(right.bot.createdAt) - Date.parse(left.bot.createdAt);
}

function isPinned(entry: ChatEntry): boolean {
  return entry.bot.pinned;
}

function sectionIdOf(entry: ChatEntry): string {
  return entry.bot.sectionId;
}

function sameTag(label: string, tag: string): boolean {
  return label.trim().toLowerCase() === tag.trim().toLowerCase();
}

function searchableText(entry: ChatEntry): string {
  return `${entry.bot.name} ${entry.bot.label}`;
}

function matchesQuery(entry: ChatEntry, query: string): boolean {
  const wanted = query.trim().toLowerCase();
  return wanted === "" || searchableText(entry).toLowerCase().includes(wanted);
}

function hasTag(entry: ChatEntry, tag: string): boolean {
  return tag === allTags || sameTag(entry.bot.label, tag);
}

export function isFiltering(filter: ChatFilter): boolean {
  return filter.query.trim() !== "" || filter.tag !== allTags;
}

export function chatEntries(bots: readonly Bot[]): ChatEntry[] {
  return bots.filter((bot) => !bot.hidden).map((bot) => ({ kind: "bot", bot }));
}

export function tagsInUse(bots: readonly Bot[]): string[] {
  const tags = new Map<string, string>();
  for (const bot of bots) {
    const tag = bot.label.trim();
    if (tag !== "" && !bot.hidden && !tags.has(tag.toLowerCase())) tags.set(tag.toLowerCase(), tag);
  }
  return [...tags.values()].toSorted((left, right) => left.localeCompare(right));
}

export function buildChatList(
  entries: readonly ChatEntry[],
  sections: readonly Section[],
  _bots: readonly Bot[],
  filter: ChatFilter,
): ChatList {
  const shown = entries
    .filter((entry) => matchesQuery(entry, filter.query) && hasTag(entry, filter.tag))
    .toSorted(inSavedOrder);
  const pinned = shown.filter(isPinned);
  const rest = shown.filter((entry) => !isPinned(entry));
  const sectionParts = sections
    .map((section) => ({
      section,
      entries: rest.filter((entry) => sectionIdOf(entry) === section.id),
    }))
    .filter((part) => part.entries.length > 0 || !isFiltering(filter));
  const known = new Set(sections.map((section) => section.id));
  const other = rest.filter((entry) => !known.has(sectionIdOf(entry)));
  return { pinned, sections: sectionParts, other };
}

export function needsOtherHeading(list: ChatList): boolean {
  return list.pinned.length > 0 || list.sections.length > 0;
}
