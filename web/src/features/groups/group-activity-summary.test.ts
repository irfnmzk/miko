import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { joinNames, summarizeActivity } from "~/features/groups/group-activity-summary";

const scout = botFixture({ id: "scout", name: "Scout" });
const writer = botFixture({ id: "writer", name: "Writer" });
const editor = botFixture({ id: "editor", name: "Editor" });
const tester = botFixture({ id: "tester", name: "Tester" });

describe("joinNames", () => {
  it("names one or two bots and counts the rest", () => {
    expect(joinNames([scout])).toBe("Scout");
    expect(joinNames([scout, writer])).toBe("Scout and Writer");
    expect(joinNames([scout, writer, editor, tester])).toBe("Scout, Writer and 2 more");
  });
});

describe("summarizeActivity", () => {
  it("puts every working bot on one line and every waiting bot on another", () => {
    const summaries = summarizeActivity([
      { bot: scout, state: "working" },
      { bot: writer, state: "waiting" },
      { bot: editor, state: "working" },
    ]);

    expect(summaries.map((summary) => `${summary.names} ${summary.rest}`)).toEqual([
      "Scout and Editor are working…",
      "Writer will answer after its current work",
    ]);
  });

  it("shows nothing when no bot is busy", () => {
    expect(summarizeActivity([])).toEqual([]);
  });
});
