import { describe, expect, it } from "vite-plus/test";

import { backgroundDrawerPosition } from "~/features/chat/background-drawer-position";

describe("background drawer position", () => {
  it("keeps the background command bar outside the composer", () => {
    expect(backgroundDrawerPosition).toBe("bottom-[calc(100%-1px)]");
  });
});
