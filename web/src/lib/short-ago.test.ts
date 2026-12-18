import { describe, expect, it } from "vite-plus/test";

import { shortAgo } from "~/lib/short-ago";

const now = Date.parse("2026-12-18T12:00:00Z");

describe("shortAgo", () => {
  it("says now for the last minute", () => {
    expect(shortAgo("2026-12-18T11:59:30Z", now)).toBe("now");
  });

  it("counts minutes, hours and days", () => {
    expect(shortAgo("2026-12-18T11:58:00Z", now)).toBe("2m");
    expect(shortAgo("2026-12-17T21:00:00Z", now)).toBe("15h");
    expect(shortAgo("2026-12-15T12:00:00Z", now)).toBe("3d");
  });

  it("says nothing without a time", () => {
    expect(shortAgo("", now)).toBe("");
  });
});
