import type { Bot, Group, Section } from "~/api/types";

export type ChatEntry = { kind: "bot"; bot: Bot } | { kind: "group"; group: Group };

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
  return entry.kind === "bot" ? `bot:${entry.bot.id}` : `group:${entry.group.id}`;
}

function entryActivity(entry: ChatEntry): number {
  if (entry.kind === "bot") return Date.parse(entry.bot.lastReplyAt || entry.bot.createdAt);
  return Date.parse(entry.group.lastMessageAt || entry.group.createdAt);
}

function newestFirst(left: ChatEntry, right: ChatEntry): number {
  return entryActivity(right) - entryActivity(left);
}

function isPinned(entry: ChatEntry): boolean {
  return entry.kind === "bot" ? entry.bot.pinned : entry.group.pinned;
}

function sectionIdOf(entry: ChatEntry): string {
  return entry.kind === "bot" ? entry.bot.sectionId : entry.group.sectionId;
}

function sameTag(label: string, tag: string): boolean {
  return label.trim().toLowerCase() === tag.trim().toLowerCase();
}

function membersOf(group: Group, bots: readonly Bot[]): Bot[] {
  return bots.filter((bot) => group.botIds.includes(bot.id));
}

function searchableText(entry: ChatEntry, bots: readonly Bot[]): string {
  if (entry.kind === "bot") return `${entry.bot.name} ${entry.bot.label}`;
  const members = membersOf(entry.group, bots).map((bot) => `${bot.name} ${bot.label}`);
  return [entry.group.name, ...members].join(" ");
}

function matchesQuery(entry: ChatEntry, query: string, bots: readonly Bot[]): boolean {
  const wanted = query.trim().toLowerCase();
  return wanted === "" || searchableText(entry, bots).toLowerCase().includes(wanted);
}

function hasTag(entry: ChatEntry, tag: string, bots: readonly Bot[]): boolean {
  if (tag === allTags) return true;
  if (entry.kind === "bot") return sameTag(entry.bot.label, tag);
  return membersOf(entry.group, bots).some((bot) => sameTag(bot.label, tag));
}

export function isFiltering(filter: ChatFilter): boolean {
  return filter.query.trim() !== "" || filter.tag !== allTags;
}

export function chatEntries(bots: readonly Bot[], groups: readonly Group[]): ChatEntry[] {
  const botEntries: ChatEntry[] = bots
    .filter((bot) => !bot.hidden)
    .map((bot) => ({ kind: "bot", bot }));
  const groupEntries: ChatEntry[] = groups.map((group) => ({ kind: "group", group }));
  return [...botEntries, ...groupEntries];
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
  bots: readonly Bot[],
  filter: ChatFilter,
): ChatList {
  const shown = entries
    .filter((entry) => matchesQuery(entry, filter.query, bots) && hasTag(entry, filter.tag, bots))
    .toSorted(newestFirst);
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
