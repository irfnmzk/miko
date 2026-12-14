import { describe, expect, it } from "vite-plus/test";

import { hasValidMemberCount, toggleMember } from "~/features/groups/member-selection";

describe("toggleMember", () => {
  it("adds a bot that is not chosen yet", () => {
    expect(toggleMember(["a"], "b")).toEqual(["a", "b"]);
  });

  it("removes a bot that is already chosen", () => {
    expect(toggleMember(["a", "b"], "a")).toEqual(["b"]);
  });

  it("stops adding at ten bots", () => {
    const ten = Array.from({ length: 10 }, (_, index) => `bot-${index}`);
    expect(toggleMember(ten, "eleventh")).toEqual(ten);
  });
});

describe("hasValidMemberCount", () => {
  it("needs at least two bots", () => {
    expect(hasValidMemberCount(["a"])).toBe(false);
    expect(hasValidMemberCount(["a", "b"])).toBe(true);
  });
});
