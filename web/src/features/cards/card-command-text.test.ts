import { describe, expect, it } from "vite-plus/test";

import { commandCardNote } from "~/features/cards/card-command-text";

describe("command card text", () => {
  it("says why the command needs approval as a sentence", () => {
    expect(commandCardNote({ line: "git push", directory: "~/miko", reason: "pushes code" })).toBe(
      "Pushes code",
    );
  });

  it("has no note without a reason", () => {
    expect(commandCardNote({ line: "git push", directory: "", reason: "" })).toBeUndefined();
  });
});
