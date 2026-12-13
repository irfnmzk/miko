import { describe, expect, it } from "vite-plus/test";

import {
  allFilesCollapsed,
  toggledAllFiles,
  toggledFileKeys,
  withFileCollapsed,
} from "~/features/diff/diff-file-collapse";

describe("diff file collapse", () => {
  it("toggles one file", () => {
    expect([...toggledFileKeys(new Set(), "a")]).toEqual(["a"]);
    expect([...toggledFileKeys(new Set(["a"]), "a")]).toEqual([]);
  });

  it("keeps the same set when a file already has the asked state", () => {
    const current = new Set(["a"]);
    expect(withFileCollapsed(current, "a", true)).toBe(current);
  });

  it("collapses every file unless all are collapsed already", () => {
    expect([...toggledAllFiles(["a", "b"], new Set(["a"]))]).toEqual(["a", "b"]);
    expect([...toggledAllFiles(["a", "b"], new Set(["a", "b"]))]).toEqual([]);
  });

  it("does not call an empty file list collapsed", () => {
    expect(allFilesCollapsed([], new Set())).toBe(false);
  });
});
