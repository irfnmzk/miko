import { describe, expect, it } from "vite-plus/test";

import { nextShownPanel, settledPanel } from "~/features/panel/side-panel-phase";

describe("nextShownPanel", () => {
  it("slides a panel in over the chat when none was open", () => {
    expect(nextShownPanel(null, "details", false)).toEqual({ key: "details", phase: "entering" });
  });

  it("swaps one panel for another in place", () => {
    const open = { key: "thread:t1", phase: "open" as const };
    expect(nextShownPanel(open, "details", false)).toEqual({ key: "details", phase: "swapped" });
  });

  it("keeps the closing panel on screen while it slides out", () => {
    const open = { key: "details", phase: "open" as const };
    const leaving = nextShownPanel(open, null, false);
    expect(leaving).toEqual({ key: "details", phase: "leaving" });
    expect(nextShownPanel(leaving, null, false)).toBe(leaving);
    expect(settledPanel(leaving)).toBeNull();
  });

  it("opens and closes at once when motion is reduced", () => {
    expect(nextShownPanel(null, "details", true)).toEqual({ key: "details", phase: "open" });
    expect(nextShownPanel({ key: "details", phase: "open" }, null, true)).toBeNull();
  });

  it("leaves an unchanged panel alone", () => {
    const open = { key: "details", phase: "open" as const };
    expect(nextShownPanel(open, "details", false)).toBe(open);
  });
});
