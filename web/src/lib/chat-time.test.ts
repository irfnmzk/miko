import { describe, expect, it } from "vite-plus/test";

import { chatTime } from "~/lib/chat-time";

const now = new Date(2026, 11, 14, 21, 43);

describe("chatTime", () => {
  it("shows the clock for today", () => {
    const today = new Date(2026, 11, 14, 9, 5).toISOString();
    expect(chatTime(today, now)).toBe(
      new Date(2026, 11, 14, 9, 5).toLocaleTimeString(undefined, {
        hour: "2-digit",
        minute: "2-digit",
      }),
    );
  });

  it("says Yesterday for the day before", () => {
    expect(chatTime(new Date(2026, 11, 13, 23, 0).toISOString(), now)).toBe("Yesterday");
  });

  it("shows the weekday within a week and the date after that", () => {
    const thursday = new Date(2026, 11, 10, 12, 0);
    const older = new Date(2026, 10, 2, 12, 0);
    expect(chatTime(thursday.toISOString(), now)).toBe(
      thursday.toLocaleDateString(undefined, { weekday: "short" }),
    );
    expect(chatTime(older.toISOString(), now)).toBe(
      older.toLocaleDateString(undefined, { day: "numeric", month: "short" }),
    );
  });

  it("is empty when there is no time", () => {
    expect(chatTime("", now)).toBe("");
  });
});
