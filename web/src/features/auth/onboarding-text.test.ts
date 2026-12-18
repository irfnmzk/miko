import { describe, expect, it } from "vite-plus/test";

import type { Me } from "~/api/types";
import { asksForWorkspaceName, workspacePlaceholder } from "~/features/auth/onboarding-text";

function meFixture(patch: Partial<Me> = {}): Me {
  return {
    id: "me",
    name: "",
    role: "owner",
    workspaceName: "",
    limits: {
      credits: 0,
      dollars: 0,
      bots: 0,
      cpus: 0,
      memoryMb: 0,
      computers: 0,
      storageMb: 0,
      unlimited: true,
      creditsResets: "",
    },
    usage: { credits: 0, dollars: 0, bots: 0, cpus: 0, memoryMb: 0, computers: 0, storageBytes: 0 },
    hosting: {
      mode: "server",
      members: true,
      devices: true,
      standaloneComputers: true,
      localMachine: false,
      registerPc: false,
    },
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
});
