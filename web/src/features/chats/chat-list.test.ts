import { describe, expect, it } from "vite-plus/test";

import type { Bot, Group, Section } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import {
  allTags,
  buildChatList,
  chatEntries,
  entryId,
  needsOtherHeading,
  tagsInUse,
} from "~/features/chats/chat-list";

function bot(id: string, change: Partial<Bot> = {}): Bot {
  return botFixture({
    id,
    name: id,
    sessionId: `${id}-chat`,
    createdAt: "2026-12-15T10:00:00Z",
    ...change,
  });
}

function group(id: string, botIds: string[], change: Partial<Group> = {}): Group {
  return groupFixture({
    id,
    name: id,
    sessionId: `${id}-chat`,
    botIds,
    createdAt: "2026-12-15T10:00:00Z",
    ...change,
  });
}

const website: Section = { id: "website", name: "Website", createdAt: "2026-12-15T09:00:00Z" };
const homeLab: Section = { id: "home-lab", name: "Home lab", createdAt: "2026-12-15T09:01:00Z" };
const noFilter = { query: "", tag: allTags };

describe("buildChatList", () => {
  it("puts pinned chats first, then sections, then everything else", () => {
    const bots = [
      bot("scout", { pinned: true, sectionId: "website" }),
      bot("writer", { sectionId: "website" }),
      bot("helper"),
    ];
    const groups = [group("launch", ["scout", "writer"], { sectionId: "home-lab" })];

    const list = buildChatList(chatEntries(bots, groups), [website, homeLab], bots, noFilter);

    expect(list.pinned.map(entryId)).toEqual(["bot:scout"]);
    expect(list.sections.map((part) => part.entries.map(entryId))).toEqual([
      ["bot:writer"],
      ["group:launch"],
    ]);
    expect(list.other.map(entryId)).toEqual(["bot:helper"]);
  });

  it("orders chats by their latest message", () => {
    const bots = [
      bot("quiet", { lastReplyAt: "2026-12-15T11:00:00Z" }),
      bot("busy", { lastReplyAt: "2026-12-15T12:00:00Z" }),
    ];
    const groups = [group("launch", ["quiet", "busy"], { lastMessageAt: "2026-12-15T11:30:00Z" })];

    const list = buildChatList(chatEntries(bots, groups), [], bots, noFilter);

    expect(list.other.map(entryId)).toEqual(["bot:busy", "group:launch", "bot:quiet"]);
  });

  it("shows a group under a tag when one of its bots has it", () => {
    const bots = [bot("coder", { label: "coding" }), bot("writer", { label: "writing" })];
    const groups = [group("launch", ["coder", "writer"]), group("notes", ["writer", "writer"])];

    const list = buildChatList(chatEntries(bots, groups), [], bots, {
      query: "",
      tag: "Coding",
    });

    expect(list.other.map(entryId).toSorted()).toEqual(["bot:coder", "group:launch"]);
  });

  it("keeps empty sections only while nothing is filtered", () => {
    const bots = [bot("scout")];

    const plain = buildChatList(chatEntries(bots, []), [website], bots, noFilter);
    const searched = buildChatList(chatEntries(bots, []), [website], bots, {
      query: "sco",
      tag: allTags,
    });

    expect(plain.sections).toHaveLength(1);
    expect(searched.sections).toHaveLength(0);
  });

  it("treats a chat in a deleted section as unsorted", () => {
    const bots = [bot("scout", { sectionId: "gone" })];

    const list = buildChatList(chatEntries(bots, []), [], bots, noFilter);

    expect(list.other.map(entryId)).toEqual(["bot:scout"]);
    expect(needsOtherHeading(list)).toBe(false);
  });

  it("leaves hidden bots out", () => {
    const bots = [bot("scout", { hidden: true })];

    const list = buildChatList(chatEntries(bots, []), [], bots, noFilter);

    expect(list.other).toEqual([]);
  });
});

describe("tagsInUse", () => {
  it("lists each tag once, sorted, ignoring case and hidden bots", () => {
    const bots = [
      bot("a", { label: "research" }),
      bot("b", { label: "Coding" }),
      bot("c", { label: "coding" }),
      bot("d", { label: "secret", hidden: true }),
    ];

    expect(tagsInUse(bots)).toEqual(["Coding", "research"]);
  });
});
