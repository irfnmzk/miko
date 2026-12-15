import { describe, expect, it } from "vite-plus/test";

import { phoneHeading, settingsCrumbs } from "~/features/settings/settings-breadcrumb";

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

describe("phoneHeading", () => {
  it("goes back to the list from a section", () => {
    expect(phoneHeading("computers", undefined)).toEqual({
      title: "Computers",
      backLabel: "Settings",
      backTo: "list",
    });
  });

  it("goes back to the section from a connection", () => {
    expect(phoneHeading("connections", linear)).toEqual({
      title: "Linear",
      backLabel: "Connections",
      backTo: "section",
    });
  });
});
