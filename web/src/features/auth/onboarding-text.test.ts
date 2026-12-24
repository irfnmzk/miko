import { describe, expect, it } from "vite-plus/test";

import type { Me } from "~/api/types";
import {
  canGoBackFromOnboarding,
  asksForWorkspaceName,
  workspacePlaceholder,
} from "~/features/auth/onboarding-text";
import type { DeviceState } from "~/state/device-store";

function meFixture(patch: Partial<Me> = {}): Me {
  return {
    id: "me",
    name: "",
    role: "owner",
    workspaceName: "",
    limits: {
      spend: {},
      bots: 0,
      cpus: 0,
      memoryMb: 0,
      computers: 0,
      storageMb: 0,
      unlimited: true,
      spendResets: "",
    },
    usage: { spent: {}, bots: 0, cpus: 0, memoryMb: 0, computers: 0, storageBytes: 0 },
    hosting: {
      mode: "server",
      members: true,
      devices: true,
      standaloneComputers: true,
      localMachine: false,
      registerPc: false,
      phoneSharing: false,
    },
    ...patch,
  };
}

function deviceFixture(patch: Partial<DeviceState> = {}): DeviceState {
  return {
    mode: "local",
    server: "",
    servers: [],
    appVersion: null,
    update: null,
    pcs: [],
    ...patch,
  };
}

describe("onboarding", () => {
  it("asks the owner to name a workspace that has no name yet", () => {
    expect(asksForWorkspaceName(meFixture())).toBe(true);
  });

  it("does not ask members or owners of a named workspace", () => {
    expect(asksForWorkspaceName(meFixture({ role: "member" }))).toBe(false);
    expect(asksForWorkspaceName(meFixture({ workspaceName: "Home" }))).toBe(false);
  });

  it("suggests a workspace name from the person's name", () => {
    expect(workspacePlaceholder("Irfan")).toBe("Irfan's miko");
    expect(workspacePlaceholder("  ")).toBe("My miko");
  });

  it("offers Back only after the desktop connected to a server", () => {
    expect(canGoBackFromOnboarding(null)).toBe(false);
    expect(canGoBackFromOnboarding(deviceFixture())).toBe(false);
    expect(canGoBackFromOnboarding(deviceFixture({ mode: "server" }))).toBe(true);
  });
});
