import { describe, expect, it } from "vite-plus/test";

import { diffFileEntries, diffLineStat, renderablePatch } from "~/features/diff/diff-rendering";

const patch = `diff --git a/src/app.ts b/src/app.ts
index 1111111..2222222 100644
--- a/src/app.ts
+++ b/src/app.ts
@@ -1,3 +1,3 @@
 const first = 1;
-const second = 2;
+const second = 3;
 const third = 4;
diff --git a/notes.md b/notes.md
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/notes.md
@@ -0,0 +1,2 @@
+# Notes
+Remember the milk.
`;

describe("renderablePatch", () => {
  it("parses every file of a git patch", () => {
    const result = renderablePatch(patch, "test");
    expect(result?.kind).toBe("files");
    if (result?.kind !== "files") return;
    expect(diffFileEntries(result.files).map((entry) => entry.filePath)).toEqual([
      "src/app.ts",
      "notes.md",
    ]);
  });

  it("counts added and removed lines across files", () => {
    const result = renderablePatch(patch, "test");
    if (result?.kind !== "files") throw new Error("expected files");
    expect(diffLineStat(result.files)).toEqual({ additions: 3, deletions: 1 });
  });

  it("has nothing to render for an empty patch", () => {
    expect(renderablePatch("  \n", "test")).toBeNull();
  });

  it("gives repeated files their own keys", () => {
    const result = renderablePatch(patch, "test");
    if (result?.kind !== "files") throw new Error("expected files");
    const [first] = result.files;
    if (first === undefined) throw new Error("expected a file");
    const keys = diffFileEntries([first, first]).map((entry) => entry.fileKey);
    expect(new Set(keys).size).toBe(2);
  });
});
