import { describe, expect, it } from "vite-plus/test";

import type { Computer } from "~/api/types";
import { ErrorBotsWorking, ErrorNeedsForce } from "~/api/types";
import {
  confirmLabel,
  deleteDescription,
  deleteStepFor,
  stepDescription,
} from "~/features/computers/delete-computer-text";

function computer(patch: Partial<Computer> = {}): Computer {
  return {
    id: "builds",
    ownerId: "me",
    name: "builds",
    machineId: "vps",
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
    ...patch,
  };
}

describe("deleting a computer", () => {
  it("says its bots keep their files", () => {
    expect(deleteDescription(computer({ botIds: ["a", "b"] }))).toBe(
      "2 bots use this computer. Their files are saved and come back when they get a new computer.",
    );
    expect(deleteDescription(computer({ botIds: ["a"] }))).toContain("1 bot uses this computer.");
  });

  it("says what goes when no bot uses it", () => {
    expect(deleteDescription(computer())).toBe("Its container and files are removed.");
    expect(deleteDescription(computer({ pc: true }))).toBe(
      "miko forgets this PC. Files on it stay there.",
    );
  });

  it("asks to stop working bots or to delete anyway after the server refuses", () => {
    expect(deleteStepFor(ErrorBotsWorking)).toBe("stop-bots");
    expect(deleteStepFor(ErrorNeedsForce)).toBe("force");
    expect(deleteStepFor("")).toBeNull();
    expect(confirmLabel("stop-bots")).toBe("Stop and delete");
    expect(confirmLabel("force")).toBe("Delete anyway");
    expect(stepDescription("force", computer(), "Couldn't save.")).toMatch(/^Couldn't save\. /);
  });
});
