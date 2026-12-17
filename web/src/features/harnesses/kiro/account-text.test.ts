import { describe, expect, it } from "vite-plus/test";

import type { AgentAccount } from "~/api/types";
import { accountNote } from "~/features/harnesses/kiro/account-text";

function accountFixture(patch: Partial<AgentAccount> = {}): AgentAccount {
  return {
    id: "a1",
    label: "kiro-01",
    email: "kiro01@example.com",
    reserved: false,
    status: "ready",
    plan: "KIRO PRO+",
    used: 120,
    included: 2000,
    percent: 6,
    resetsOn: "",
    outUntil: "",
    problem: "",
    checkedAt: "",
    bots: [],
    ...patch,
  };
}

describe("accountNote", () => {
  it("says nothing about a ready account", () => {
    expect(accountNote(accountFixture())).toBe("");
  });

  it("says when a spent account comes back", () => {
    expect(accountNote(accountFixture({ status: "out", outUntil: "2027-01-01" }))).toContain(
      "Out until",
    );
  });

  it("warns about a nearly full account", () => {
    expect(accountNote(accountFixture({ status: "full" }))).toBe("Nearly full");
  });
});
