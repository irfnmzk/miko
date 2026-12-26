import { describe, expect, it } from "vite-plus/test";

import { chatViewportClassName } from "~/features/chat/chat-viewport";

describe("chat viewport", () => {
  it("uses the measured viewport height without flexing over the keyboard", () => {
    expect(chatViewportClassName).toContain("h-[var(--visual-viewport-height,100svh)]");
    expect(chatViewportClassName).toContain("max-md:flex-none");
  });
});
