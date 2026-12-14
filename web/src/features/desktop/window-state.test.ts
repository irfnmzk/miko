import { describe, expect, it } from "vite-plus/test";

import { readMaximised } from "~/features/desktop/window-state";

describe("window state", () => {
  it("reads whether the window is maximised", () => {
    expect(readMaximised({ maximised: true })).toBe(true);
    expect(readMaximised({ maximised: false })).toBe(false);
  });

  it("treats anything unexpected as not maximised", () => {
    expect(readMaximised(null)).toBe(false);
    expect(readMaximised({ maximised: "yes" })).toBe(false);
  });
});
