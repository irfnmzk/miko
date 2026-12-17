import { describe, expect, it } from "vite-plus/test";

import { shownSection, visibleSettingsSections } from "~/features/settings/settings-sections";

describe("settings sections", () => {
  it("shows members and providers only to the owner", () => {
    const forMember = visibleSettingsSections(false).map((entry) => entry.section);
    const forOwner = visibleSettingsSections(true).map((entry) => entry.section);
    expect(forMember).not.toContain("members");
    expect(forMember).not.toContain("harnesses");
    expect(forOwner).toContain("members");
    expect(forOwner).toContain("harnesses");
  });

  it("opens the account section when a member asks for an owner section", () => {
    expect(shownSection("harnesses", false)).toBe("account");
    expect(shownSection("harnesses", true)).toBe("harnesses");
    expect(shownSection("devices", false)).toBe("devices");
  });
});
