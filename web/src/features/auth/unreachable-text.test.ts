import { describe, expect, it } from "vite-plus/test";

import { otherWorkspaces } from "~/features/auth/unreachable-text";
import { thisComputerTarget } from "~/features/desktop/desktop-bridge";

describe("workspaces to go to while one is down", () => {
  it("offers this computer and the other saved servers, not the one that is down", () => {
    const device = {
      mode: "server",
      server: "http://down.example",
      servers: ["http://down.example", "https://up.example"],
      appVersion: null,
      update: null,
      pcs: [],
    };
    const targets = otherWorkspaces(device, "http://down.example").map((row) => row.target);
    expect(targets).toEqual([thisComputerTarget, "https://up.example"]);
  });
});
