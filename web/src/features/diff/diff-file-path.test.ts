import { describe, expect, it } from "vite-plus/test";

import { matchDiffFilePath } from "~/features/diff/diff-file-path";

const patchPaths = ["src/app.ts", "app.ts", "docs/readme.md"];

describe("matchDiffFilePath", () => {
  it("matches an absolute tool call path inside the session folder", () => {
    expect(matchDiffFilePath("/work/repo/src/app.ts", "/work/repo", patchPaths)).toBe("src/app.ts");
  });

  it("accepts a session folder with a trailing slash", () => {
    expect(matchDiffFilePath("/work/repo/docs/readme.md", "/work/repo/", patchPaths)).toBe(
      "docs/readme.md",
    );
  });

  it("matches a path the patch already names", () => {
    expect(matchDiffFilePath("src/app.ts", "/work/repo", patchPaths)).toBe("src/app.ts");
  });

  it("falls back to the longest patch path the tool call path ends with", () => {
    expect(matchDiffFilePath("/elsewhere/repo/src/app.ts", "/work/repo", patchPaths)).toBe(
      "src/app.ts",
    );
  });

  it("does not match a file name that only shares its last characters", () => {
    expect(matchDiffFilePath("/work/repo/myapp.ts", "/work/repo", ["app.ts"])).toBeNull();
  });

  it("returns null when the patch does not hold the file", () => {
    expect(matchDiffFilePath("/work/repo/src/other.ts", "/work/repo", patchPaths)).toBeNull();
  });
});
