import { describe, expect, it } from "vite-plus/test";

import type { Hosting } from "~/api/types";
import { shownSection, visibleSettingsSections } from "~/features/settings/settings-sections";

const server: Hosting = {
  mode: "server",
  members: true,
  devices: true,
  standaloneComputers: true,
  localMachine: false,
  registerPc: false,
  phoneSharing: false,
};

const desktop: Hosting = { ...server, mode: "desktop", members: false, devices: false };

describe("settings sections", () => {
  it("shows members and providers only to the owner", () => {
    const forMember = visibleSettingsSections(false, server).map((entry) => entry.section);
    const forOwner = visibleSettingsSections(true, server).map((entry) => entry.section);
    expect(forMember).not.toContain("members");
    expect(forMember).not.toContain("harnesses");
    expect(forOwner).toContain("members");
    expect(forOwner).toContain("harnesses");
  });

  it("hides members and devices when miko runs in the desktop app", () => {
    const sections = visibleSettingsSections(true, desktop).map((entry) => entry.section);
    expect(sections).not.toContain("members");
    expect(sections).not.toContain("devices");
    expect(sections).toContain("computers");
  });

  it("opens the account section when a member asks for an owner section", () => {
    expect(shownSection("harnesses", false, server)).toBe("account");
    expect(shownSection("harnesses", true, server)).toBe("harnesses");
    expect(shownSection("devices", false, server)).toBe("devices");
    expect(shownSection("devices", true, desktop)).toBe("account");
  });
});
