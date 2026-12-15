import { describe, expect, it } from "vite-plus/test";

import type { Computer } from "~/api/types";
import { botNamesOn, computerAddress } from "~/features/computers/computer-text";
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
