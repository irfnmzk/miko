import type { Hosting } from "~/api/types";
import {
  shownWorkspaceSettingsSection,
  visibleWorkspaceSettingsSections,
  type WorkspaceSettingsSection,
} from "~/features/settings/section-visibility";

export type PhoneSettingsSection = Exclude<WorkspaceSettingsSection, "appearance">;

export interface PhoneSettingsEntry {
  section: PhoneSettingsSection;
  label: string;
  ownerOnly: boolean;
  allowedBy?: "members" | "devices";
}

export const phoneSettingsSections: PhoneSettingsEntry[] = [
  { section: "account", label: "Account", ownerOnly: false },
  { section: "members", label: "Members", ownerOnly: true, allowedBy: "members" },
  { section: "connections", label: "Connections", ownerOnly: false },
  { section: "vault", label: "Vault", ownerOnly: false },
  { section: "computers", label: "Computers", ownerOnly: false },
  { section: "harnesses", label: "Harnesses", ownerOnly: true },
  { section: "devices", label: "Devices", ownerOnly: false, allowedBy: "devices" },
  { section: "about", label: "About", ownerOnly: false },
];

export function visiblePhoneSettingsSections(
  owner: boolean,
  hosting: Hosting,
): PhoneSettingsEntry[] {
  return visibleWorkspaceSettingsSections(phoneSettingsSections, owner, hosting);
}

export function shownPhoneSettingsSection(
  section: PhoneSettingsSection,
  owner: boolean,
  hosting: Hosting,
): PhoneSettingsSection {
  return shownWorkspaceSettingsSection(phoneSettingsSections, section, owner, hosting);
}

export function isOwner(role: string): boolean {
  return role === "owner";
}
