import { describe, expect, it } from "vite-plus/test";

import type { MemberLimits, MemberUsage } from "~/api/types";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";
import {
  countText,
  spendText,
  memoryText,
  resetText,
  roleText,
  storageText,
  usageLines,
} from "~/features/members/limits-text";

const kiro = { id: "kiro", name: "Kiro", costUnit: "credits" };
const claude = { id: "claude", name: "Claude Code", costUnit: "usd" };

function limitsFixture(patch: Partial<MemberLimits> = {}): MemberLimits {
  return {
    spend: { kiro: 100 },
    bots: 3,
    cpus: 4,
    memoryMb: 8192,
    computers: 2,
    storageMb: 5120,
    unlimited: false,
    spendResets: "2027-01-01T00:00:00Z",
    ...patch,
  };
}

const usage: MemberUsage = {
  spent: { kiro: 12.5, claude: 3 },
  bots: 1,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageBytes: 1288490189,
};

describe("limits text", () => {
  it("shows a harness's spend against its monthly limit in its own unit", () => {
    expect(spendText(kiro, usage, limitsFixture())).toBe(
      `${formatCredits(12.5)} of ${formatCredits(100)}`,
    );
    expect(spendText(claude, usage, limitsFixture({ spend: { claude: 10 } }))).toBe(
      "$3.00 of $10.00",
    );
  });

  it("says there is no limit when a harness has none", () => {
    expect(spendText(kiro, usage, limitsFixture({ spend: {} }))).toBe(
      `${formatCredits(12.5)} · No limit`,
    );
  });

  it("says the owner is unlimited", () => {
    const owner = limitsFixture({ unlimited: true });
    expect(spendText(kiro, usage, owner)).toBe(`${formatCredits(12.5)} · Unlimited`);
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
    expect(resetText("2027-01-01T12:00:00Z")).toMatch(/^Monthly limits reset on /);
  });

  it("names the owner and members", () => {
    expect(roleText("owner")).toBe("Owner");
    expect(roleText("member")).toBe("Member");
  });

  it("lists this month's usage for every harness and limit", () => {
    const lines = usageLines([kiro, claude], usage, limitsFixture());
    expect(lines.map((line) => line.label)).toEqual([
      "Kiro",
      "Claude Code",
      "Bots",
      "Computers",
      "CPUs",
      "Memory",
      "Storage",
    ]);
    expect(lines[2]?.value).toBe("1 of 3");
    expect(lines[0]?.spendLeft?.percent).toBe(13);
    expect(lines[1]?.spendLeft).toBeNull();
  });
});
