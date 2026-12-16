import type { Me } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import { possessive } from "~/features/members/member-names";

export function asksForWorkspaceName(me: Me): boolean {
  return me.role === MemberRoleOwner && me.workspaceName === "";
}

export function workspacePlaceholder(name: string): string {
  const trimmed = name.trim();
  return trimmed === "" ? "My miko" : `${possessive(trimmed)} miko`;
}
