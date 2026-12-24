import { describe, expect, it } from "vite-plus/test";

import { updateRowText } from "@/updates/update-row-text";

describe("updateRowText", () => {
  it("offers the new version while idle", () => {
    expect(updateRowText("v0.1.29", "idle", 0, "")).toMatchObject({
      label: "Update to v0.1.29",
      pressable: true,
    });
  });

  it("shows the download progress and can't be pressed while downloading", () => {
    expect(updateRowText("v0.1.29", "downloading", 42, "")).toMatchObject({
      value: "42%",
      pressable: false,
    });
  });

  it("shows the error and can be pressed again after a failure", () => {
    expect(updateRowText("v0.1.29", "failed", 0, "Checksum mismatch")).toMatchObject({
      description: "Checksum mismatch",
      pressable: true,
    });
  });
});
