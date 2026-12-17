import { describe, expect, it } from "vite-plus/test";

import { memberFixture } from "~/features/members/member-fixture";
import { memberUsageText, memberTitle } from "~/features/members/member-row-text";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";

const limits = {
  credits: 50,
  dollars: 0,
  bots: 2,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageMb: 5120,
  unlimited: false,
  creditsResets: "",
};
const usage = {
  credits: 10,
  dollars: 0,
  bots: 1,
  cpus: 1,
  memoryMb: 2048,
  computers: 1,
  storageBytes: 1288490189,
};

describe("member row text", () => {
  it("marks your own row", () => {
    expect(memberTitle(memberFixture({ name: "Irfan", me: true }))).toBe("Irfan (you)");
    expect(memberTitle(memberFixture({ name: "Rina" }))).toBe("Rina");
  });

  it("names someone who has not picked a name yet", () => {
    expect(memberTitle(memberFixture({ name: "" }))).toBe("Someone");
  });

  it("shows the role, credits this month and storage against the limits", () => {
    expect(memberUsageText(memberFixture({ limits, usage }))).toBe(
      `Member · ${formatCredits(10)} of ${formatCredits(50)} credits this month · 1.2 GB of 5 GB stored`,
    );
  });

  it("shows the owner's storage without a limit", () => {
    const owner = memberFixture({ role: "owner", limits: { ...limits, unlimited: true }, usage });
    expect(memberUsageText(owner).endsWith(" · 1.2 GB stored")).toBe(true);
  });

  it("shows only the role when limits are not shared", () => {
    expect(memberUsageText(memberFixture({ role: "owner" }))).toBe("Owner");
  });
});
