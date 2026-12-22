import { describe, expect, it } from "vite-plus/test";

import type { AvailableUpdate } from "~/state/device-store";

import { updateStatus } from "~/features/settings/update-status";

const base: AvailableUpdate = {
  version: "v0.2.0",
  page: "https://github.com/irfnmzk/miko/releases/tag/v0.2.0",
  download:
    "https://github.com/irfnmzk/miko/releases/download/v0.2.0/miko-desktop-linux-amd64.tar.gz",
  updatedBy: null,
  updating: false,
  problem: null,
};

describe("updateStatus", () => {
  it("offers the update button when the app installs updates itself", () => {
    expect(updateStatus({ ...base, updatedBy: "app" })).toMatchObject({
      title: "miko v0.2.0 is available",
      action: "update",
      actionLabel: "Update",
    });
  });

  it("shows the problem and offers to try again after a failed update", () => {
    expect(updateStatus({ ...base, updatedBy: "app", problem: "no network" })).toMatchObject({
      detail: "Couldn't update: no network",
      actionLabel: "Try again",
    });
  });

  it("shows progress without a button while updating", () => {
    expect(updateStatus({ ...base, updatedBy: "app", updating: true })).toMatchObject({
      title: "Updating to miko v0.2.0…",
      action: "none",
    });
  });

  it("points a package install at the system's software updates", () => {
    expect(updateStatus({ ...base, updatedBy: "system" })).toMatchObject({
      detail: "Install it from your system's software updates.",
      action: "none",
    });
  });

  it("links the download, or the release page when there is no file for this install", () => {
    expect(updateStatus(base)).toMatchObject({ action: "download", link: base.download });
    expect(updateStatus({ ...base, download: null }).link).toBe(base.page);
  });
});
