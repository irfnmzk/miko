import type { Member } from "~/api/types";
import { describe, expect, it } from "vite-plus/test";

import { displayedMemberName, filterMembers } from "@/bot-settings/member-filter";

const members: Member[] = [
  { id: "a", name: "Alice Adams", role: "member", me: false, createdAt: "" },
  { id: "b", name: "Beatriz", role: "member", me: false, createdAt: "" },
  { id: "c", name: "", role: "member", me: false, createdAt: "" },
];

describe("workspace member filtering", () => {
  it("shows every loaded member before a query narrows the list", () => {
    expect(filterMembers(members, "")).toEqual(members);
  });

  it("matches displayed names without case sensitivity or outer whitespace", () => {
    expect(filterMembers(members, "  ALI ")).toEqual([members[0]]);
    expect(filterMembers(members, "bea")).toEqual([members[1]]);
  });

  it("uses the displayed fallback name and reports no unmatched member", () => {
    expect(displayedMemberName(members[2]!)).toBe("Someone");
    expect(filterMembers(members, "someone")).toEqual([members[2]]);
    expect(filterMembers(members, "nobody")).toEqual([]);
  });
});
