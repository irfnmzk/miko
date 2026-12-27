import { describe, expect, it } from "vite-plus/test";

import type { Bot } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { otherGroupId, sectionGroupId } from "~/features/chats/chat-order";

import {
  bottomOf,
  dropPlaceAt,
  edgeScrollOffset,
  gapOffset,
  layoutVersion,
  type PlacedRow,
  placeRows,
  rowHeight,
} from "@/bots/bot-drag-layout";
import { botListRows } from "@/bots/bot-list-rows";
import { emptyWorkspace } from "@/live/live-store";

const workspaces = [
  { server: "http://a", name: "a" },
  { server: "http://b", name: "b" },
];

const website = sectionGroupId("website");

function rowsOf(bots: Bot[], fontScale = 1): PlacedRow[] {
  const sections = [{ id: "website", name: "Website", createdAt: "2026-12-01T00:00:00Z" }];
  const byServer = {
    "http://a": { ...emptyWorkspace, myId: "me", bots, sections },
    "http://b": { ...emptyWorkspace, myId: "me", bots: [botFixture({ id: "far" })] },
  };
  return placeRows(botListRows(workspaces, byServer, "http://a"), fontScale);
}

const rows = rowsOf([
  botFixture({ id: "docs", sectionId: "website" }),
  botFixture({ id: "alpha", position: 0 }),
  botFixture({ id: "beta", position: 1 }),
  botFixture({ id: "theirs", ownerId: "rina" }),
]);

function rowOf(placed: PlacedRow[], key: string): PlacedRow {
  const found = placed.find(({ row }) => row.key === `http://a-${key}`);
  if (found === undefined) throw new Error(`no row ${key}`);
  return found;
}

const docs = rowOf(rows, "docs");
const alpha = rowOf(rows, "alpha");
const beta = rowOf(rows, "beta");
const otherHeading = rowOf(rows, "other");

describe("dropPlaceAt", () => {
  it("keeps the bot's own place while the finger is over it", () => {
    const place = dropPlaceAt(rows, alpha, alpha.offset + 5);
    expect(place).toEqual({ groupId: otherGroupId, index: 0, insertionOffset: alpha.offset });
  });

  it("goes below a row once the finger passes its middle", () => {
    const middle = beta.offset + beta.height / 2;
    expect(dropPlaceAt(rows, alpha, middle - 1)?.index).toBe(0);
    expect(dropPlaceAt(rows, alpha, middle + 1)).toEqual({
      groupId: otherGroupId,
      index: 1,
      insertionOffset: bottomOf(beta),
    });
  });

  it("goes above or below a row in another section", () => {
    expect(dropPlaceAt(rows, beta, docs.offset + 1)).toEqual({
      groupId: website,
      index: 0,
      insertionOffset: docs.offset,
    });
    expect(dropPlaceAt(rows, beta, bottomOf(docs) - 1)).toEqual({
      groupId: website,
      index: 1,
      insertionOffset: bottomOf(docs),
    });
  });

  it("goes last in the group above when the finger is over the top of a heading", () => {
    expect(dropPlaceAt(rows, beta, otherHeading.offset + 1)).toEqual({
      groupId: website,
      index: 1,
      insertionOffset: bottomOf(docs),
    });
  });

  it("goes first in a group when the finger is over the bottom of its heading", () => {
    expect(dropPlaceAt(rows, docs, bottomOf(otherHeading) - 1)).toEqual({
      groupId: otherGroupId,
      index: 0,
      insertionOffset: alpha.offset,
    });
  });

  it("goes into an empty section", () => {
    const loose = rowsOf([botFixture({ id: "alpha" })]);
    const empty = rowOf(loose, "section-website-empty");
    expect(dropPlaceAt(loose, rowOf(loose, "alpha"), empty.offset + 1)).toEqual({
      groupId: website,
      index: 0,
      insertionOffset: bottomOf(empty),
    });
  });

  it("stays in the bot's own workspace and out of Shared with you", () => {
    expect(dropPlaceAt(rows, alpha, bottomOf(rows.at(-1)))?.insertionOffset).toBe(bottomOf(beta));
    expect(dropPlaceAt(rows, alpha, 0)?.groupId).toBe(website);
  });
});

describe("gapOffset", () => {
  it("moves the rows between the old and the new place", () => {
    expect(gapOffset(beta.offset, alpha, bottomOf(beta))).toBe(-alpha.height);
    expect(gapOffset(docs.offset, alpha, docs.offset)).toBe(alpha.height);
    expect(gapOffset(beta.offset, alpha, docs.offset)).toBe(0);
  });

  it("moves nothing while no bot is dragged", () => {
    expect(gapOffset(beta.offset, null, null)).toBe(0);
  });
});

describe("edgeScrollOffset", () => {
  const scroll = { finger: 300, offset: 100, visibleHeight: 600, contentHeight: 1000, elapsed: 16 };

  it("scrolls only near the top and bottom edges", () => {
    expect(edgeScrollOffset(scroll)).toBe(100);
    expect(edgeScrollOffset({ ...scroll, finger: 0 })).toBe(92);
    expect(edgeScrollOffset({ ...scroll, finger: 600 })).toBe(108);
  });

  it("stops at both ends of the list", () => {
    expect(edgeScrollOffset({ ...scroll, finger: 0, offset: 3 })).toBe(0);
    expect(edgeScrollOffset({ ...scroll, finger: 600, offset: 398 })).toBe(400);
  });
});

function versionOf(patch: Partial<Bot>): string {
  const bots = [botFixture({ id: "alpha", ...patch }), botFixture({ id: "beta", position: 1 })];
  return layoutVersion(
    rowsOf(bots).map(({ row }) => row),
    1,
  );
}

describe("rowHeight", () => {
  it("makes space for both bot text roles at enlarged font sizes", () => {
    expect(rowHeight("bot", 1)).toBe(68);
    expect(rowHeight("bot", 2)).toBe(110);
  });

  it("makes headings and empty groups grow with text", () => {
    expect(rowHeight("heading", 1)).toBe(33);
    expect(rowHeight("heading", 2)).toBe(50);
    expect(rowHeight("empty", 2)).toBe(46);
  });
});

describe("layoutVersion", () => {
  it("changes when a bot moves, not when it replies", () => {
    expect(versionOf({ lastReply: "Done" })).toBe(versionOf({}));
    expect(versionOf({ position: 2 })).not.toBe(versionOf({}));
    expect(versionOf({ sectionId: "website" })).not.toBe(versionOf({}));
  });
});
