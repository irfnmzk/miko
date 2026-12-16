import { describe, expect, it } from "vite-plus/test";

import { memberFixture } from "~/features/members/member-fixture";
import { memberCreditsText, memberTitle } from "~/features/members/member-row-text";
import { formatCredits } from "~/features/providers/usage-text";

const limits = {
  credits: 50,
  bots: 2,
  cpus: 2,
  memoryMb: 4096,
  computers: 1,
  unlimited: false,
  creditsResets: "",
};
const usage = { credits: 10, bots: 1, cpus: 1, memoryMb: 2048, computers: 1 };

describe("member row text", () => {
  it("marks your own row", () => {
    expect(memberTitle(memberFixture({ name: "Irfan", me: true }))).toBe("Irfan (you)");
    expect(memberTitle(memberFixture({ name: "Rina" }))).toBe("Rina");
  });

  it("names someone who has not picked a name yet", () => {
    expect(memberTitle(memberFixture({ name: "" }))).toBe("Someone");
  });

  it("shows the role and credits this month against the limit", () => {
    expect(memberCreditsText(memberFixture({ limits, usage }))).toBe(
      `Member · ${formatCredits(10)} of ${formatCredits(50)} credits this month`,
    );
  });

  it("shows only the role when limits are not shared", () => {
    expect(memberCreditsText(memberFixture({ role: "owner" }))).toBe("Owner");
  });
});
