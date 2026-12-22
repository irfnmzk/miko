import { describe, expect, it } from "vite-plus/test";

import { memberFixture } from "~/features/members/member-fixture";
import { memberUsageText, memberTitle } from "~/features/members/member-row-text";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";

const harnesses = [
  { id: "kiro", name: "Kiro", costUnit: "credits" },
  { id: "claude", name: "Claude Code", costUnit: "usd" },
  { id: "miko", name: "miko", costUnit: "usd" },
];
const limits = {
  spend: { kiro: 50 },
  bots: 2,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  storageMb: 5120,
  unlimited: false,
  spendResets: "",
};
const usage = {
  spent: { kiro: 10, claude: 1.5 },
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

  it("shows the role, each harness used or limited this month and storage", () => {
    expect(memberUsageText(memberFixture({ limits, usage }), harnesses)).toBe(
      `Member · Kiro ${formatCredits(10)} of ${formatCredits(50)} · Claude Code $1.50 · No limit this month · 1.2 GB of 5 GB stored`,
    );
  });

  it("shows the owner's storage without a limit", () => {
    const owner = memberFixture({ role: "owner", limits: { ...limits, unlimited: true }, usage });
    expect(memberUsageText(owner, harnesses).endsWith(" · 1.2 GB stored")).toBe(true);
  });

  it("shows only the role when limits are not shared", () => {
    expect(memberUsageText(memberFixture({ role: "owner" }), harnesses)).toBe("Owner");
  });
});
