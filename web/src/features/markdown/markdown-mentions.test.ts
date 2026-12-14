import { describe, expect, it } from "vite-plus/test";

import { withMentions } from "~/features/markdown/markdown-mentions";
import { markdownTree } from "~/features/markdown/markdown-tree";

const members = [{ botId: "box", name: "Box tester", description: "" }];

function mentionNames(text: string): string[] {
  const json = JSON.stringify(withMentions(markdownTree(text), members));
  return [...json.matchAll(/"dataMentionName":"([^"]+)"/g)].map((match) => match[1] ?? "");
}

describe("withMentions", () => {
  it("marks a member's mention inside the reply text", () => {
    expect(mentionNames("Thanks **@Box tester**, can you check it?")).toEqual(["Box tester"]);
  });

  it("leaves code and links alone", () => {
    expect(mentionNames("Run `@Box tester` or see [@Box tester](https://example.com)")).toEqual([]);
  });

  it("does not change the cached tree", () => {
    const text = "@Box tester hi";
    withMentions(markdownTree(text), members);
    expect(JSON.stringify(markdownTree(text))).not.toContain("dataMentionName");
  });
});
