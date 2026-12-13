import { describe, expect, it } from "vite-plus/test";

import {
  buildFileTreePathUpdates,
  shouldRebuildFileTree,
} from "~/features/files/file-tree-path-updates";

describe("buildFileTreePathUpdates", () => {
  it("removes a folder once instead of each path inside it", () => {
    const updates = buildFileTreePathUpdates(
      ["src/", "src/a.ts", "src/lib/", "readme.md"],
      ["readme.md"],
    );
    expect(updates).toEqual([{ type: "remove", path: "src/", recursive: true }]);
  });

  it("adds new paths parents first", () => {
    const updates = buildFileTreePathUpdates(["readme.md"], ["readme.md", "src/a.ts", "src/"]);
    expect(updates).toEqual([
      { type: "add", path: "src/" },
      { type: "add", path: "src/a.ts" },
    ]);
  });
});

describe("shouldRebuildFileTree", () => {
  it("keeps batching small changes", () => {
    const updates = buildFileTreePathUpdates(["a"], ["a", "b"]);
    expect(shouldRebuildFileTree(["a"], ["a", "b"], updates)).toBe(false);
  });
});
