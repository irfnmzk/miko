import type { Me } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";
import type { DeviceState } from "~/state/device-store";
import { possessive } from "~/features/members/member-names";

export function asksForWorkspaceName(me: Me): boolean {
  return me.role === MemberRoleOwner && me.workspaceName === "";
}

export function canGoBackFromOnboarding(device: DeviceState | null): boolean {
  return device?.mode === "server";
}

export function workspacePlaceholder(name: string): string {
  const trimmed = name.trim();
  return trimmed === "" ? "My miko" : `${possessive(trimmed)} miko`;
}
