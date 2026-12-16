import { describe, expect, it } from "vite-plus/test";

import { homeStorageText } from "~/features/bots/home-backup-text";

describe("home storage text", () => {
  it("shows how much the bot's saved home takes", () => {
    const save = {
      savedAt: "2026-12-16T11:57:00Z",
      bytes: 412 * 1024 * 1024,
      files: 1840,
      error: "",
    };
    expect(homeStorageText(save)).toBe("412 MB");
  });

  it("says when the home was never saved", () => {
    expect(homeStorageText({ savedAt: "", bytes: 0, files: 0, error: "" })).toBe("Not saved yet");
  });
});
