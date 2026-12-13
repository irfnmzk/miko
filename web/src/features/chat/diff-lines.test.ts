import { describe, expect, it } from "vite-plus/test";

import { diffLineCounts, diffLines } from "~/features/chat/diff-lines";

describe("diffLines", () => {
  it("keeps two lines of context around the changed lines", () => {
    const lines = diffLines({
      path: "notes.txt",
      oldText: "one\ntwo\nthree\nfour\nfive\nsix\n",
      newText: "one\ntwo\nthree\nFOUR\nfive\nsix\n",
    });
    expect(lines.map((line) => [line.kind, line.text])).toEqual([
      ["context", "two"],
      ["context", "three"],
      ["deletion", "four"],
      ["addition", "FOUR"],
      ["context", "five"],
      ["context", "six"],
    ]);
  });

  it("shows a new file as only additions", () => {
    const lines = diffLines({ path: "new.txt", oldText: "", newText: "first\nsecond" });
    expect(diffLineCounts(lines)).toEqual({ additions: 2, deletions: 0 });
  });
});
