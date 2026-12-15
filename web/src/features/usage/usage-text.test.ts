import { describe, expect, it } from "vite-plus/test";

import type { Usage } from "~/api/types";
import {
  creditsLeft,
  filledWidth,
  formatCredits,
  isRunningLow,
  countingNote,
  leftLine,
  spendShare,
} from "~/features/usage/usage-text";

function usageFixture(patch: Partial<Usage> = {}): Usage {
  return {
    available: true,
    problem: "",
    agent: "Kiro",
    plan: "KIRO PRO+",
    resetsOn: "",
    used: 281.14,
    included: 2000,
    percent: 14.1,
    details: [],
    checkedAt: "",
    since: "",
    counting: "",
    bots: [],
    groups: [],
    ...patch,
  };
}

describe("usage text", () => {
  it("counts the credits left", () => {
    expect(creditsLeft(usageFixture())).toBeCloseTo(1718.86);
    expect(creditsLeft(usageFixture({ used: 2100 }))).toBe(0);
  });

  it("adds the reset day when kiro gives one", () => {
    expect(leftLine(usageFixture())).toBe(`${formatCredits(1718.86)} left`);
    expect(leftLine(usageFixture({ resetsOn: "2027-01-01" }))).toContain("left · resets on");
  });

  it("warns from 90% used and never overfills the bar", () => {
    expect(isRunningLow(usageFixture())).toBe(false);
    expect(isRunningLow(usageFixture({ percent: 92 }))).toBe(true);
    expect(filledWidth(usageFixture({ percent: 130 }))).toBe("100%");
  });
});

describe("spending", () => {
  it("sizes each bar against the biggest spender", () => {
    expect(spendShare(5, 20)).toBe("25%");
    expect(spendShare(0, 0)).toBe("0%");
  });

  it("says when miko started counting after the month began", () => {
    expect(countingNote(usageFixture({ since: "2026-12-01", counting: "2026-12-15" }))).toContain(
      "earlier credits aren't split by bot",
    );
    expect(countingNote(usageFixture({ since: "2026-12-01", counting: "2026-11-20" }))).toContain(
      "Credits used since",
    );
  });
});
