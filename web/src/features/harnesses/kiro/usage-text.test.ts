import { describe, expect, it } from "vite-plus/test";

import type { Usage } from "~/api/types";
import {
  creditsLeft,
  formatCredits,
  leftLine,
  spendShare,
  usedOfIncluded,
} from "~/features/harnesses/kiro/usage-text";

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
    people: [],
    accounts: [],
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

  it("shows used credits out of the plan, or that they were never read", () => {
    expect(usedOfIncluded(120, 500)).toBe("120 / 500");
    expect(usedOfIncluded(0, 0)).toBe("Not checked yet");
  });
});

describe("spending", () => {
  it("sizes each bar against the biggest spender", () => {
    expect(spendShare(5, 20)).toBe("25%");
    expect(spendShare(0, 0)).toBe("0%");
  });
});
