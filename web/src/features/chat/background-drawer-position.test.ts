import { describe, expect, it } from "vite-plus/test";

import { backgroundDrawerPosition } from "~/features/chat/background-drawer-position";

describe("background drawer position", () => {
  it("joins the background command bar to the composer", () => {
    expect(backgroundDrawerPosition).toBe(
      "bottom-[calc(100%-var(--chat-composer-attachment-overlap))]",
    );
  });
});
