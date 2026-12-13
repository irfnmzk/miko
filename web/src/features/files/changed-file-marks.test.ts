import { describe, expect, it } from "vite-plus/test";

import { renderablePatch } from "~/features/diff/diff-rendering";
import { changedFileMarks } from "~/features/files/changed-file-marks";

const patch = `diff --git a/src/app.ts b/src/app.ts
index 1111111..2222222 100644
--- a/src/app.ts
+++ b/src/app.ts
@@ -1 +1 @@
-old
+new
diff --git a/src/new.ts b/src/new.ts
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/src/new.ts
@@ -0,0 +1 @@
+hello
diff --git a/old.md b/old.md
deleted file mode 100644
index 4444444..0000000
--- a/old.md
+++ /dev/null
@@ -1 +0,0 @@
-bye
`;

describe("changedFileMarks", () => {
  it("marks each file in an uncommitted patch with its change", () => {
    const renderable = renderablePatch(patch, "test");
    const files = renderable?.kind === "files" ? renderable.files : [];
    expect(changedFileMarks(files)).toEqual([
      { path: "src/app.ts", status: "modified" },
      { path: "src/new.ts", status: "added" },
      { path: "old.md", status: "deleted" },
    ]);
  });
});
