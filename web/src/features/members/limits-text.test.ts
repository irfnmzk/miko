import { describe, expect, it } from "vite-plus/test";

import type { MemberLimits, MemberUsage } from "~/api/types";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";
import {
  countText,
  creditsText,
  memoryText,
  resetText,
  roleText,
  storageText,
  usageLines,
} from "~/features/members/limits-text";

function limitsFixture(patch: Partial<MemberLimits> = {}): MemberLimits {
  return {
    credits: 100,
    dollars: 0,
    bots: 3,
    cpus: 4,
    memoryMb: 8192,
    computers: 2,
    storageMb: 5120,
    unlimited: false,
    creditsResets: "2027-01-01T00:00:00Z",
    ...patch,
  };
}

const usage: MemberUsage = {
  credits: 12.5,
  dollars: 0,
  bots: 1,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageBytes: 1288490189,
};

describe("limits text", () => {
  it("shows credits used against the monthly limit", () => {
    expect(creditsText(usage, limitsFixture())).toBe(
      `${formatCredits(12.5)} of ${formatCredits(100)}`,
    );
  });

  it("says there is no credit limit when the limit is zero", () => {
    expect(creditsText(usage, limitsFixture({ credits: 0 }))).toBe(
      `${formatCredits(12.5)} · No limit`,
    );
  });

  it("says the owner is unlimited", () => {
    const owner = limitsFixture({ unlimited: true });
    expect(creditsText(usage, owner)).toBe(`${formatCredits(12.5)} · Unlimited`);
    expect(countText(1, 3, true)).toBe("1 · Unlimited");
  });

  it("counts bots and computers against their limits", () => {
    expect(countText(1, 3, false)).toBe("1 of 3");
  });

  it("shows memory in gigabytes", () => {
    expect(memoryText(4096, 8192, false)).toBe("4 GB of 8 GB");
    expect(memoryText(1536, 0, true)).toBe("1.5 GB · Unlimited");
  });

  it("shows saved homes against the storage limit", () => {
    expect(storageText(1288490189, 5120, false)).toBe("1.2 GB of 5 GB");
    expect(storageText(412 * 1024 * 1024, 0, true)).toBe("412 MB · Unlimited");
  });

  it("leaves the reset line out when the date is unreadable", () => {
    expect(resetText("soon")).toBe("");
    expect(resetText("2027-01-01T12:00:00Z")).toMatch(/^Credits reset on /);
  });

  it("names the owner and members", () => {
    expect(roleText("owner")).toBe("Owner");
    expect(roleText("member")).toBe("Member");
  });

  it("lists this month's usage for every limit", () => {
    const lines = usageLines(usage, limitsFixture());
    expect(lines.map((line) => line.label)).toEqual([
      "Credits",
      "Bots",
      "Computers",
      "CPUs",
      "Memory",
      "Storage",
    ]);
    expect(lines[1]?.value).toBe("1 of 3");
  });
});
