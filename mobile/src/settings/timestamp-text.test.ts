import { describe, expect, it } from "vite-plus/test";

import { accountResetText, vaultTimestampText } from "@/settings/timestamp-text";

describe("accountResetText", () => {
  it("uses the device locale and local time zone without a zone label", () => {
    expect(
      accountResetText("2027-01-01T00:00:00Z", {
        locale: "en-US",
        timeZone: "America/Los_Angeles",
      }),
    ).toBe("Resets Dec 31, 2026, 4:00 PM.");
  });

  it("hides an invalid reset timestamp", () => {
    expect(accountResetText("not a timestamp")).toBe("");
  });
});

describe("vaultTimestampText", () => {
  it("uses a compact localized date and time without fractional seconds", () => {
    expect(
      vaultTimestampText("2026-12-28T12:15:57.415126995Z", {
        locale: "id-ID",
        timeZone: "Asia/Jakarta",
      }),
    ).toBe("28/12/26, 19.15");
  });

  it("hides an invalid activity timestamp", () => {
    expect(vaultTimestampText("not a timestamp")).toBe("");
  });
});
