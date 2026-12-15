import { describe, expect, it } from "vite-plus/test";

import { settingsCrumbs } from "~/features/settings/settings-breadcrumb";

const linear = { title: "Linear" };

describe("settingsCrumbs", () => {
  it("shows the section under settings", () => {
    expect(settingsCrumbs("connections", undefined).map((crumb) => crumb.label)).toEqual([
      "Settings",
      "Connections",
    ]);
  });

  it("lets the section crumb go back from a connection", () => {
    const crumbs = settingsCrumbs("connections", linear);
    expect(crumbs.map((crumb) => crumb.label)).toEqual(["Settings", "Connections", "Linear"]);
    expect(crumbs[1]?.target).toBe("section");
  });
});
