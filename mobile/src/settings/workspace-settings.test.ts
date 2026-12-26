import { describe, expect, it } from "vite-plus/test";

import type { Hosting } from "~/api/types";

import {
  isOwner,
  shownPhoneSettingsSection,
  visiblePhoneSettingsSections,
} from "@/settings/workspace-settings";

const hosted: Hosting = {
  mode: "server",
  members: true,
  devices: true,
  standaloneComputers: true,
  localMachine: false,
  registerPc: false,
  phoneSharing: false,
};

describe("visiblePhoneSettingsSections", () => {
  it("hides owner-only workspace controls from members", () => {
    expect(visiblePhoneSettingsSections(false, hosted).map((entry) => entry.section)).toEqual([
      "account",
      "connections",
      "vault",
      "computers",
      "devices",
      "about",
    ]);
  });

  it("hides hosted-only sections when the workspace does not provide them", () => {
    expect(
      visiblePhoneSettingsSections(true, { ...hosted, members: false, devices: false }).map(
        (entry) => entry.section,
      ),
    ).not.toContain("members");
    expect(
      visiblePhoneSettingsSections(true, { ...hosted, members: false, devices: false }).map(
        (entry) => entry.section,
      ),
    ).not.toContain("devices");
  });

  it("redirects an unavailable deep link to account", () => {
    expect(shownPhoneSettingsSection("members", false, hosted)).toBe("account");
  });
});

describe("isOwner", () => {
  it("recognizes only owner roles", () => {
    expect(isOwner("owner")).toBe(true);
    expect(isOwner("member")).toBe(false);
  });
});
