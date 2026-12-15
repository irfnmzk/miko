import { describe, expect, it } from "vite-plus/test";

import type { Computer } from "~/api/types";
import {
  botNamesOn,
  canTurnOnThisDevice,
  computerAddress,
  thisDeviceNote,
} from "~/features/computers/computer-text";
import { isFormComplete, portNumber } from "~/features/computers/use-add-computer";

function computerFixture(patch: Partial<Computer> = {}): Computer {
  return {
    id: "laptop",
    name: "Laptop",
    kind: "ssh",
    host: "laptop.local",
    port: 22,
    user: "zuck",
    runtime: "podman",
    fingerprint: "SHA256:abc",
    botIds: [],
    createdAt: "",
    ...patch,
  };
}

describe("computer text", () => {
  it("shows the sign-in address and leaves out the default port", () => {
    expect(computerAddress(computerFixture())).toBe("zuck@laptop.local · Podman");
    expect(computerAddress(computerFixture({ port: 2222, runtime: "docker" }))).toBe(
      "zuck@laptop.local:2222 · Docker",
    );
  });

  it("describes a desktop app's computer without an address", () => {
    expect(computerAddress(computerFixture({ kind: "device" }))).toBe(
      "A desktop app, while it's open",
    );
  });

  it("says what using this device as a computer means", () => {
    const ready = {
      name: "laptop",
      on: false,
      connected: false,
      runtimeChecked: true,
      runtimeProblem: "",
    };
    expect(thisDeviceNote(ready)).toBe("Bots can work on laptop while this app is open.");
    expect(thisDeviceNote({ ...ready, on: true })).toBe("Connecting…");
    expect(thisDeviceNote({ ...ready, on: true, connected: true })).toBe(
      "Connected. Bots on laptop work while this app is open.",
    );
  });

  it("keeps the switch off until the device can run the computer", () => {
    const missing = {
      name: "laptop",
      on: false,
      connected: false,
      runtimeChecked: true,
      runtimeProblem: "Docker isn't installed on this machine.",
    };
    expect(canTurnOnThisDevice(missing)).toBe(false);
    expect(canTurnOnThisDevice({ ...missing, runtimeChecked: false, runtimeProblem: "" })).toBe(
      false,
    );
    expect(canTurnOnThisDevice({ ...missing, runtimeProblem: "" })).toBe(true);
    expect(thisDeviceNote(missing)).toBe(
      "Docker isn't installed on this machine. Install Docker or Podman here to lend this device to your bots.",
    );
  });

  it("describes the built-in computer without an address", () => {
    expect(computerAddress(computerFixture({ kind: "built-in" }))).toBe("Runs next to miko");
  });

  it("names the bots on a computer and skips unknown ones", () => {
    const names = new Map([["bot1", "Scout"]]);
    expect(botNamesOn(computerFixture({ botIds: ["bot1", "gone"] }), names)).toBe("Scout");
    expect(botNamesOn(computerFixture(), names)).toBe("No bots");
  });
});

describe("add computer form", () => {
  it("reads the port as a number and treats junk as missing", () => {
    expect(portNumber(" 2222 ")).toBe(2222);
    expect(portNumber("abc")).toBe(0);
  });

  it("needs a name, a host and a user", () => {
    const form = {
      name: "Laptop",
      host: "laptop.local",
      port: "22",
      user: "zuck",
      runtime: "docker" as const,
    };
    expect(isFormComplete(form)).toBe(true);
    expect(isFormComplete({ ...form, user: " " })).toBe(false);
  });
});
