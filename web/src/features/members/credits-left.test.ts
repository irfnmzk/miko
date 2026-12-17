import { describe, expect, it } from "vite-plus/test";

import { creditsLeft, creditsPercent } from "~/features/members/limits-text";

const usage = {
  credits: 0,
  dollars: 0,
  bots: 0,
  cpus: 0,
  memoryMb: 0,
  computers: 0,
  storageBytes: 0,
};
const limits = {
  credits: 100,
  dollars: 0,
  bots: 5,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageMb: 5120,
  unlimited: false,
  creditsResets: "",
};

describe("creditsLeft", () => {
  it("says how many credits a member has left", () => {
    expect(creditsLeft({ ...usage, credits: 42 }, limits)).toEqual({
      text: "58 credits left this month",
      level: "fine",
    });
  });

  it("warns once 80 percent is used", () => {
    expect(creditsLeft({ ...usage, credits: 85 }, limits)?.level).toBe("low");
  });

  it("says when nothing is left", () => {
    expect(creditsLeft({ ...usage, credits: 120 }, limits)).toEqual({
      text: "No credits left this month",
      level: "out",
    });
  });

  it("shows nothing for the owner or a member without a credit limit", () => {
    expect(creditsLeft(usage, { ...limits, unlimited: true })).toBeNull();
    expect(creditsLeft(usage, { ...limits, credits: 0 })).toBeNull();
  });
});

describe("creditsPercent", () => {
  it("fills the bar by the share of the month's credits used", () => {
    expect(creditsPercent({ ...usage, credits: 42 }, limits)).toBe(42);
    expect(creditsPercent({ ...usage, credits: 150 }, limits)).toBe(100);
  });

  it("has no bar without a credit limit", () => {
    expect(creditsPercent(usage, { ...limits, unlimited: true })).toBeNull();
    expect(creditsPercent(usage, { ...limits, credits: 0 })).toBeNull();
  });
});
