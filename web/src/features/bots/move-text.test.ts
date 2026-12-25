import { describe, expect, it } from "vite-plus/test";

import type { Computer } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import {
  choosableComputers,
  computerChipText,
  computerName,
  isOnUnreadyBuiltIn,
  movingPlaceholder,
  moveProgressText,
} from "~/features/bots/move-text";

const bazzite: Computer = {
  id: "bazzite",
  ownerId: "me",
  name: "Bazzite",
  machineId: "m-bazzite",
  standalone: false,
  pc: false,
  cpus: 2,
  memoryMb: 4096,
  status: "active",
  outdated: false,
  problem: "",
  step: "",
  botIds: [],
  createdAt: "",
};

describe("move progress", () => {
  it("says the first setup can take a while", () => {
    const text = moveProgressText(
      { computerId: "bazzite", step: "preparing", copiedBytes: 0, totalBytes: 0, error: "" },
      [bazzite],
    );
    expect(text).toContain("Moving to Bazzite: setting it up");
    expect(text).toContain("a few minutes");
  });

  it("says when the files are being copied", () => {
    const text = moveProgressText(
      { computerId: "bazzite", step: "copying", copiedBytes: 0, totalBytes: 0, error: "" },
      [bazzite],
    );
    expect(text).toBe("Moving to Bazzite. Copying the home folder.");
  });

  it("says how much of the home folder is copied", () => {
    const megabyte = 1024 * 1024;
    const move = { computerId: "bazzite", step: "copying", error: "" };
    const known = { ...move, copiedBytes: 40 * megabyte, totalBytes: 100 * megabyte };
    const unknown = { ...move, copiedBytes: 40 * megabyte, totalBytes: 0 };
    expect(moveProgressText(known, [bazzite])).toBe(
      "Moving to Bazzite. Copying the home folder: 40 MB of 100 MB",
    );
    expect(moveProgressText(unknown, [bazzite])).toBe(
      "Moving to Bazzite. Copying the home folder: 40 MB",
    );
  });
});

describe("composer computer chip", () => {
  const builtIn: Computer = {
    ...bazzite,
    id: "built-in",
    name: "This machine",
    machineId: "local",
  };

  it("names the bot's computer", () => {
    expect(computerChipText(botFixture(), [builtIn, bazzite])).toBe("This machine");
  });

  it("says where the bot is moving and freezes the composer", () => {
    const moving = botFixture({
      name: "Tomang",
      move: { computerId: "bazzite", step: "copying", copiedBytes: 0, totalBytes: 0, error: "" },
    });
    expect(computerChipText(moving, [builtIn, bazzite])).toBe("Moving to Bazzite…");
    expect(movingPlaceholder(moving)).toBe("Tomang is moving to another computer…");
  });

  it("does not freeze the composer after a failed move", () => {
    const failed = botFixture({
      move: {
        computerId: "bazzite",
        step: "failed",
        copiedBytes: 0,
        totalBytes: 0,
        error: "offline",
      },
    });
    expect(computerChipText(failed, [builtIn, bazzite])).toBe("This machine");
    expect(movingPlaceholder(failed)).toBeNull();
  });
});

describe("built-in computer not set up", () => {
  it("warns only bots on the built-in computer once the check says so", () => {
    const onBuiltIn = botFixture();
    const onLaptop = botFixture({ computerId: "bazzite" });
    expect(isOnUnreadyBuiltIn(onBuiltIn, false)).toBe(true);
    expect(isOnUnreadyBuiltIn(onBuiltIn, null)).toBe(false);
    expect(isOnUnreadyBuiltIn(onLaptop, false)).toBe(false);
    expect(
      computerChipText(onBuiltIn, [{ ...bazzite, id: "built-in", name: "This machine" }], true),
    ).toBe("This machine · not set up");
  });
});

describe("no computer", () => {
  it("says so when the bot's computer isn't listed, as on a server without the built-in one", () => {
    expect(computerChipText(botFixture(), [], true)).toBe("No computer");
    expect(computerChipText(botFixture(), [bazzite])).toBe("No computer");
  });
});

describe("computer choices", () => {
  it("leaves released computers out of the picker", () => {
    const released: Computer = { ...bazzite, id: "old", status: "released" };
    expect(choosableComputers([bazzite, released], "me").map((computer) => computer.id)).toEqual([
      "bazzite",
    ]);
  });

  it("leaves another member's computers out of the picker", () => {
    const theirs: Computer = { ...bazzite, id: "theirs", ownerId: "ada" };
    expect(choosableComputers([bazzite, theirs], "me").map((computer) => computer.id)).toEqual([
      "bazzite",
    ]);
  });
});

describe("move confirmation", () => {
  it("names the computer the bot moves to", () => {
    expect(computerName([bazzite], "bazzite")).toBe("Bazzite");
  });

  it("falls back when the computer is gone", () => {
    expect(computerName([bazzite], "gone")).toBe("another computer");
  });
});
