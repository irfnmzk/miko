import { describe, expect, it } from "vite-plus/test";

import { lastSeenText } from "~/features/devices/device-text";

const now = Date.parse("2026-12-16T09:00:00Z");

describe("device text", () => {
  it("says how long ago a device was used", () => {
    expect(lastSeenText("2026-12-16T08:30:00Z", now)).toBe("Active now");
    expect(lastSeenText("2026-12-15T21:00:00Z", now)).toBe("Active 12 hours ago");
    expect(lastSeenText("2026-12-06T09:00:00Z", now)).toBe("Active 10 days ago");
  });
});
