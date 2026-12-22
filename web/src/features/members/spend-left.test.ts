import { describe, expect, it } from "vite-plus/test";

import { spendLeft, tightestSpendLeft } from "~/features/members/limits-text";

const kiro = { id: "kiro", name: "Kiro", costUnit: "credits" };
const claude = { id: "claude", name: "Claude Code", costUnit: "usd" };
const usage = {
  spent: {},
  bots: 0,
  cpus: 0,
  memoryMb: 0,
  computers: 0,
  storageBytes: 0,
};
const limits = {
  spend: { kiro: 100, claude: 20 },
  bots: 5,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageMb: 5120,
  unlimited: false,
  spendResets: "",
};

describe("spendLeft", () => {
  it("says how much of a harness a member has left", () => {
    expect(spendLeft(kiro, { ...usage, spent: { kiro: 42 } }, limits)).toEqual({
      text: "Kiro: 58 credits left this month",
      level: "fine",
      percent: 42,
    });
    expect(spendLeft(claude, { ...usage, spent: { claude: 5 } }, limits)?.text).toBe(
      "Claude Code: $15.00 left this month",
    );
  });

  it("warns once 80 percent is used", () => {
    expect(spendLeft(kiro, { ...usage, spent: { kiro: 85 } }, limits)?.level).toBe("low");
  });

  it("says when nothing is left and caps the bar at full", () => {
    expect(spendLeft(kiro, { ...usage, spent: { kiro: 120 } }, limits)).toEqual({
      text: "Kiro: nothing left this month",
      level: "out",
      percent: 100,
    });
  });

  it("shows nothing for the owner or a harness without a limit", () => {
    expect(spendLeft(kiro, usage, { ...limits, unlimited: true })).toBeNull();
    expect(spendLeft(kiro, usage, { ...limits, spend: {} })).toBeNull();
  });
});

describe("tightestSpendLeft", () => {
  it("picks the harness closest to its limit", () => {
    const spent = { kiro: 10, claude: 18 };
    expect(tightestSpendLeft([kiro, claude], { ...usage, spent }, limits)?.text).toBe(
      "Claude Code: $2.00 left this month",
    );
  });

  it("shows nothing when no harness has a limit", () => {
    expect(tightestSpendLeft([kiro, claude], usage, { ...limits, spend: {} })).toBeNull();
  });
});
