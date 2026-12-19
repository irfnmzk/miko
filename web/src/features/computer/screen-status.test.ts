import { describe, expect, it } from "vite-plus/test";

import { nextRetryDelay, screenStatusLabel } from "~/features/computer/screen-status";

describe("screen status", () => {
  it("shows nothing over a connected screen", () => {
    expect(screenStatusLabel("connected")).toBe("");
  });

  it("says the screen is starting while it connects", () => {
    expect(screenStatusLabel("connecting")).toBe("Starting the bot's screen…");
  });

  it("says when the screen can't load on this device", () => {
    expect(screenStatusLabel("unavailable")).toBe("The screen can't load on this device.");
  });

  it("doubles the retry delay up to ten seconds", () => {
    expect(nextRetryDelay(1_000)).toBe(2_000);
    expect(nextRetryDelay(8_000)).toBe(10_000);
  });
});
