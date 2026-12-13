import { describe, expect, it } from "vite-plus/test";

import type { SessionDiff } from "~/api/types";
import { diffPanelView } from "~/features/diff/diff-panel-view";

function sessionDiff(patch: Partial<SessionDiff>): SessionDiff {
  return {
    scope: "uncommitted",
    isRepository: true,
    baseRef: "",
    patch: "",
    truncated: false,
    ...patch,
  };
}

describe("diffPanelView", () => {
  it("loads until the first diff arrives", () => {
    expect(diffPanelView(null, null, null)).toEqual({ kind: "loading" });
  });

  it("shows the error when the first diff fails", () => {
    expect(diffPanelView(null, "boom", null)).toEqual({ kind: "error", message: "boom" });
  });

  it("explains a folder that is not a git repository", () => {
    expect(diffPanelView(sessionDiff({ isRepository: false }), null, null)).toEqual({
      kind: "not-repository",
    });
  });

  it("says there are no changes for an empty patch", () => {
    expect(diffPanelView(sessionDiff({}), null, null)).toEqual({ kind: "no-changes" });
  });

  it("does not call a patch cut down to nothing a lack of changes", () => {
    expect(diffPanelView(sessionDiff({ truncated: true }), null, null)).toEqual({
      kind: "no-patch",
    });
  });

  it("falls back to the raw patch when it cannot be parsed", () => {
    const raw = { kind: "raw" as const, text: "garbage", reason: "Failed to parse patch." };
    expect(diffPanelView(sessionDiff({ patch: "garbage" }), null, raw)).toEqual(raw);
  });

  it("renders files for a parsed patch", () => {
    expect(diffPanelView(sessionDiff({ patch: "x" }), null, { kind: "files", files: [] })).toEqual({
      kind: "files",
    });
  });
});
