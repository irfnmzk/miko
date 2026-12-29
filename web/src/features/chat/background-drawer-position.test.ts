import { describe, expect, it } from "vite-plus/test";

import { backgroundDrawerPosition } from "~/features/chat/background-drawer-position";

describe("background drawer position", () => {
  it("sets the attachment overlap on the positioned drawer", () => {
    expect(backgroundDrawerPosition).toBe(
      "[--chat-composer-attachment-overlap:calc(1rem+1px)] bottom-[calc(100%-var(--chat-composer-attachment-overlap))]",
    );
  });
});
