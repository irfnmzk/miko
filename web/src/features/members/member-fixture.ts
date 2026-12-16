import type { Member } from "~/api/types";

export function memberFixture(patch: Partial<Member> = {}): Member {
  return {
    id: "member",
    name: "Rina",
    role: "member",
    me: false,
    createdAt: "2026-01-01T00:00:00Z",
    ...patch,
  };
}
