import { describe, expect, it } from "vite-plus/test";

import { DiffBranch, DiffUncommitted } from "~/api/types";
import { defaultDiffScope, diffScopeLabel } from "~/features/diff/diff-scope";

describe("defaultDiffScope", () => {
  it("shows branch changes for a session on its own branch", () => {
    expect(defaultDiffScope({ branch: "demo" })).toBe(DiffBranch);
  });

  it("shows uncommitted changes for a session without a branch", () => {
    expect(defaultDiffScope({ branch: "" })).toBe(DiffUncommitted);
  });

  it("shows uncommitted changes while the session is not loaded", () => {
    expect(defaultDiffScope(null)).toBe(DiffUncommitted);
  });
});

describe("diffScopeLabel", () => {
  it("names the branch scope Changes and the working tree scope Uncommitted", () => {
    expect(diffScopeLabel(DiffBranch)).toBe("Changes");
    expect(diffScopeLabel(DiffUncommitted)).toBe("Uncommitted");
  });
});
