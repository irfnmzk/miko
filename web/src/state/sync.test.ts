import { describe, expect, it } from "vite-plus/test";

import {
  cancelItemsAround,
  captureItemsAroundRequest,
  itemsAroundRequestIsCurrent,
} from "~/state/sync";

describe("focused item page requests", () => {
  it("invalidates a pending page when its focus is superseded", () => {
    const version = captureItemsAroundRequest("session");

    expect(itemsAroundRequestIsCurrent("session", version)).toBe(true);
    cancelItemsAround("session");
    expect(itemsAroundRequestIsCurrent("session", version)).toBe(false);
  });

  it("keeps only the newest focused item page current", () => {
    const older = captureItemsAroundRequest("other-session");
    const newer = captureItemsAroundRequest("other-session");

    expect(itemsAroundRequestIsCurrent("other-session", older)).toBe(false);
    expect(itemsAroundRequestIsCurrent("other-session", newer)).toBe(true);
  });
});
