import { describe, expect, it } from "vite-plus/test";

import type { Computer, Machine } from "~/api/types";
import { ComputerArchived } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import {
  botsOn,
  canJoinAgain,
  canDelete,
  canResize,
  computerDetails,
  computerSize,
  computerStatusText,
  groupByMachine,
} from "~/features/computers/computer-text";
import {
  capacityText,
  filterMachines,
  freeText,
  roomText,
  isOverAssigned,
  limitsText,
  machineAddress,
} from "~/features/computers/machine-text";
import { isFormComplete, portNumber } from "~/features/computers/use-add-machine";

function machineFixture(patch: Partial<Machine> = {}): Machine {
  return {
    id: "vps",
    name: "vps-1",
    kind: "ssh",
    host: "vps.example",
    port: 22,
    user: "zuck",
    runtime: "podman",
    fingerprint: "SHA256:abc",
    cpus: 8,
    memoryMb: 16384,
    assignedCpus: 2,
    assignedMemoryMb: 4096,
    roomCpus: 4.4,
    roomMemoryMb: 9011,
    createdAt: "",
    ...patch,
  };
}

function computerFixture(patch: Partial<Computer> = {}): Computer {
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
    botIds: [],
    createdAt: "",
    ...patch,
  };
}

describe("machine text", () => {
  it("shows the sign-in address and leaves out the default port", () => {
    expect(machineAddress(machineFixture())).toBe("zuck@vps.example · Podman");
    expect(machineAddress(machineFixture({ port: 2222, runtime: "docker" }))).toBe(
      "zuck@vps.example:2222 · Docker",
    );
    expect(machineAddress(machineFixture({ kind: "local", runtime: "docker" }))).toBe("Docker");
  });

  it("shows how much of a machine its computers take", () => {
    expect(capacityText(machineFixture())).toBe("2 of 8 CPUs · 4 GB of 16 GB in use");
    expect(capacityText(machineFixture({ cpus: 0 }))).toBe("size not checked yet");
  });

  it("notices when more is assigned than the machine has", () => {
    expect(isOverAssigned(machineFixture())).toBe(false);
    expect(isOverAssigned(machineFixture({ assignedMemoryMb: 20000 }))).toBe(true);
  });

  it("writes limits the way the bot reads them", () => {
    expect(limitsText(2, 4096)).toBe("2 CPU · 4 GB");
    expect(limitsText(0.5, 1536)).toBe("0.5 CPU · 1.5 GB");
    expect(limitsText(0, 0)).toBe("No limits");
  });
});

describe("machine search", () => {
  it("finds machines by name or host and lists all for an empty search", () => {
    const machines = [
      machineFixture(),
      machineFixture({ id: "gpu", name: "gpu-box", host: "10.0.0.9" }),
    ];
    expect(filterMachines(machines, "GPU").map((machine) => machine.id)).toEqual(["gpu"]);
    expect(filterMachines(machines, "10.0").map((machine) => machine.id)).toEqual(["gpu"]);
    expect(filterMachines(machines, " ")).toHaveLength(2);
  });

  it("says how much room a computer may take", () => {
    expect(roomText(machineFixture())).toBe(
      "Up to 4.4 CPU · 8.8 GB on vps-1 (computers can use 80% of a machine).",
    );
    expect(roomText(machineFixture(), 2, 4096)).toContain("Up to 6.4 CPU · 12.8 GB");
    expect(roomText(machineFixture({ cpus: 0 }))).toBe("miko hasn't checked vps-1's size yet.");
  });

  it("says how much a machine still has free", () => {
    expect(freeText(machineFixture())).toBe("4.4 CPU · 8.8 GB free");
    expect(freeText(machineFixture({ cpus: 0 }))).toBe("");
  });
});

describe("computer text", () => {
  it("finds the bots on a computer and skips unknown ones", () => {
    const scout = botFixture({ id: "bot1", name: "Scout" });
    const found = botsOn(computerFixture({ botIds: ["bot1", "gone"] }), [scout]);
    expect(found.map((bot) => bot.name)).toEqual(["Scout"]);
    expect(botsOn(computerFixture(), [scout])).toEqual([]);
  });

  it("says when a standalone computer runs an old image", () => {
    const outdated = computerFixture({ standalone: true, status: "online", outdated: true });
    expect(computerStatusText(outdated)).toBe("Online · image outdated");
    expect(computerStatusText(computerFixture({ status: "waiting" }))).toBe("Waiting to join");
  });

  it("shows the limits a standalone computer reports", () => {
    const standalone = computerFixture({ standalone: true, cpus: 0, memoryMb: 0, machineId: "" });
    expect(computerSize(standalone)).toBe("No limits");
    expect(computerSize({ ...standalone, cpus: 2, memoryMb: 4096 })).toBe("2 CPU · 4 GB");
    expect(canJoinAgain({ ...standalone, status: "offline" })).toBe(true);
    expect(canJoinAgain(computerFixture())).toBe(false);
  });

  it("groups computers under their machine and standalone ones last", () => {
    const groups = groupByMachine(
      [machineFixture(), machineFixture({ id: "empty", name: "empty" })],
      [computerFixture({ id: "solo", standalone: true, machineId: "" }), computerFixture()],
    );
    expect(groups.map((group) => group.label)).toEqual(["On vps-1", "Standalone"]);
    expect(groups[0]?.computers.map((computer) => computer.id)).toEqual(["builds"]);
  });

  it("lists this pc first, with no limits and nothing to resize or delete", () => {
    const pc = computerFixture({ id: "this-pc", name: "This PC", pc: true, machineId: "" });
    const groups = groupByMachine([machineFixture()], [computerFixture(), pc]);
    expect(groups.map((group) => group.label)).toEqual(["PCs", "On vps-1"]);
    expect(computerSize(pc)).toBe("No container, no limits");
    expect(canResize(pc)).toBe(false);
    expect(canDelete(pc)).toBe(false);
  });

  it("lets a pc registered from a desktop be deleted", () => {
    const registered = computerFixture({ id: "a1b2", name: "Linux PC", pc: true, machineId: "" });
    expect(canDelete(registered)).toBe(true);
    expect(canResize(registered)).toBe(false);
  });
});

describe("add machine form", () => {
  it("reads the port as a number and treats junk as missing", () => {
    expect(portNumber(" 2222 ")).toBe(2222);
    expect(portNumber("abc")).toBe(0);
  });

  it("needs a name, a host and a user", () => {
    const form = {
      name: "vps-1",
      host: "vps.example",
      port: "22",
      user: "zuck",
      runtime: "docker" as const,
    };
    expect(isFormComplete(form)).toBe(true);
    expect(isFormComplete({ ...form, user: " " })).toBe(false);
  });
});

describe("computerDetails", () => {
  it("names the member and counts their bots on someone else's computer", () => {
    const computer = computerFixture({
      ownerId: "rina",
      botIds: ["a", "b"],
      cpus: 2,
      memoryMb: 4096,
    });
    expect(computerDetails(computer, "irfan", "Rina")).toBe("Rina's · 2 CPU · 4 GB · 2 bots");
  });

  it("keeps your own computer's line as before", () => {
    const computer = computerFixture({ ownerId: "irfan", botIds: [], cpus: 2, memoryMb: 4096 });
    expect(computerDetails(computer, "irfan", "Irfan")).toBe("2 CPU · 4 GB · No bots");
  });

  it("does not offer resizing an archived computer", () => {
    expect(canResize(computerFixture({ status: ComputerArchived }))).toBe(false);
  });
});
