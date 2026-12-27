import { describe, expect, it } from "vite-plus/test";

import { composerButton } from "@/chat/composer-button";

describe("composer button", () => {
  it("uses a red stop button while work is running and the composer is empty", () => {
    expect(composerButton(true, true)).toEqual({ stop: true, variant: "danger" });
  });

  it("uses the primary send button when work is not stoppable", () => {
    expect(composerButton(false, true)).toEqual({ stop: false, variant: "primary" });
    expect(composerButton(true, false)).toEqual({ stop: false, variant: "primary" });
  });
});
