import { describe, expect, it } from "vite-plus/test";

import { chatTime, dayKey, dayLabel, messageClock } from "~/lib/chat-time";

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

describe("dayLabel", () => {
  it("names today, yesterday and the days of this week", () => {
    const tuesday = new Date(2026, 11, 8, 12, 0);
    expect(dayLabel(new Date(2026, 11, 14, 1, 0).toISOString(), now)).toBe("Today");
    expect(dayLabel(new Date(2026, 11, 13, 23, 0).toISOString(), now)).toBe("Yesterday");
    expect(dayLabel(tuesday.toISOString(), now)).toBe(
      tuesday.toLocaleDateString(undefined, { weekday: "long" }),
    );
  });

  it("adds the year only for another year", () => {
    const november = new Date(2026, 10, 2, 12, 0);
    const lastYear = new Date(2025, 10, 2, 12, 0);
    expect(dayLabel(november.toISOString(), now)).toBe(
      november.toLocaleDateString(undefined, { day: "numeric", month: "short" }),
    );
    expect(dayLabel(lastYear.toISOString(), now)).toBe(
      lastYear.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }),
    );
  });
});

describe("messageClock and dayKey", () => {
  it("give the clock and the local day of a message", () => {
    const moment = new Date(2026, 11, 14, 9, 5);
    expect(messageClock(moment.toISOString())).toBe(
      moment.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" }),
    );
    expect(dayKey(moment.toISOString())).toBe("2026-12-14");
    expect(messageClock("")).toBe("");
  });
});
