import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import { memberStatus } from "~/features/groups/member-status";

const launch = groupFixture({ id: "launch", name: "Launch" });
const infra = groupFixture({ id: "infra", name: "Infra" });
const groups = [launch, infra];

describe("memberStatus", () => {
  it("says where a busy bot is working", () => {
    expect(memberStatus(botFixture(), launch, groups)).toBe("Idle");
    expect(memberStatus(botFixture({ running: true, workingIn: "launch" }), launch, groups)).toBe(
      "Working here",
    );
    expect(memberStatus(botFixture({ running: true, workingIn: "infra" }), launch, groups)).toBe(
      "Busy in Infra",
    );
    expect(memberStatus(botFixture({ running: true }), launch, groups)).toBe(
      "Busy in its own chat",
    );
  });
});
