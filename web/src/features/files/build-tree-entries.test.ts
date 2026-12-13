import { describe, expect, it } from "vite-plus/test";

import { buildTreeEntries } from "~/features/files/build-tree-entries";

describe("buildTreeEntries", () => {
  it("marks folders with a trailing slash", () => {
    const tree = buildTreeEntries(
      [
        { path: "src", kind: "directory" },
        { path: "src/app.ts", kind: "file" },
      ],
      [],
    );
    expect(tree.treePaths).toEqual(["src/", "src/app.ts"]);
    expect(tree.directoryPaths).toEqual(["src/"]);
  });

  it("adds search matches from unlisted folders with their ancestors", () => {
    const tree = buildTreeEntries([{ path: "readme.md", kind: "file" }], ["src/lib/util.ts"]);
    expect(tree.treePaths).toEqual(["readme.md", "src/lib/util.ts", "src/", "src/lib/"]);
    expect(tree.entryKinds.get("src/lib")).toBe("directory");
    expect(tree.entryKinds.get("src/lib/util.ts")).toBe("file");
  });
});
