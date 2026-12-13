import { describe, expect, it } from "vite-plus/test";

import { rankFilePaths } from "~/features/files/file-path-ranking";
import { filePickerMatches, groupMatchRanges } from "~/features/files/file-picker-matches";

describe("rankFilePaths", () => {
  it("matches ordered characters while allowing skipped characters", () => {
    const paths = [
      "src/TestFlags.tsx",
      "src/SubtestFlow.tsx",
      "src/useSubtestFlags.ts",
      "readme.md",
    ];
    expect(rankFilePaths(paths, "testf")).toEqual([
      "src/TestFlags.tsx",
      "src/SubtestFlow.tsx",
      "src/useSubtestFlags.ts",
    ]);
  });

  it("ranks an exact file name above a path that only contains the query", () => {
    const paths = ["docs/app/notes.md", "src/app.ts"];
    expect(rankFilePaths(paths, "app.ts")[0]).toBe("src/app.ts");
  });

  it("drops a leading ./ or @ from the query", () => {
    expect(rankFilePaths(["src/app.ts"], "./src/app")).toEqual(["src/app.ts"]);
    expect(rankFilePaths(["src/app.ts"], "@src")).toEqual(["src/app.ts"]);
  });

  it("returns paths unranked for an empty query, up to the limit", () => {
    expect(rankFilePaths(["a", "b", "c"], "  ", 2)).toEqual(["a", "b"]);
  });
});

describe("filePickerMatches", () => {
  it("highlights the matched characters in the name and the path", () => {
    expect(filePickerMatches(["src/TestFlags.tsx"], "tsfl")[0]).toEqual({
      name: "TestFlags.tsx",
      nameMatchIndices: [0, 2, 4, 5],
      path: "src/TestFlags.tsx",
      pathMatchIndices: [4, 6, 8, 9],
    });
  });

  it("groups adjacent indices into ranges", () => {
    expect(groupMatchRanges([0, 1, 2, 5, 6])).toEqual([
      [0, 3],
      [5, 7],
    ]);
  });
});
