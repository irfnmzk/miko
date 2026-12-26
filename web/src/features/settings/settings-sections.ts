import {
  CircleUserIcon,
  InfoIcon,
  BrainIcon,
  LaptopIcon,
  type LucideIcon,
  PaletteIcon,
  PlugIcon,
  ServerIcon,
  UsersIcon,
  VaultIcon,
} from "lucide-react";

import type { Hosting } from "~/api/types";
import {
  shownWorkspaceSettingsSection,
  visibleWorkspaceSettingsSections,
  type SettingsVisibilityEntry,
} from "~/features/settings/section-visibility";
import type { SettingsSection } from "~/state/settings-store";

export interface SettingsSectionEntry extends SettingsVisibilityEntry {
  label: string;
  icon: LucideIcon;
}

export const settingsSections: SettingsSectionEntry[] = [
  { section: "account", label: "Account", icon: CircleUserIcon, ownerOnly: false },
  {
    section: "members",
    label: "Members",
    icon: UsersIcon,
    ownerOnly: true,
    allowedBy: "members",
  },
  { section: "connections", label: "Connections", icon: PlugIcon, ownerOnly: false },
  { section: "vault", label: "Vault", icon: VaultIcon, ownerOnly: false },
  { section: "computers", label: "Computers", icon: ServerIcon, ownerOnly: false },
  { section: "harnesses", label: "Harnesses", icon: BrainIcon, ownerOnly: true },
  {
    section: "devices",
    label: "Devices",
    icon: LaptopIcon,
    ownerOnly: false,
    allowedBy: "devices",
  },
  { section: "appearance", label: "Appearance", icon: PaletteIcon, ownerOnly: false },
  { section: "about", label: "About", icon: InfoIcon, ownerOnly: false },
];

export function visibleSettingsSections(
  isOwner: boolean,
  hosting: Hosting,
): SettingsSectionEntry[] {
  return visibleWorkspaceSettingsSections(settingsSections, isOwner, hosting);
}

export function shownSection(
  section: SettingsSection,
  isOwner: boolean,
  hosting: Hosting,
): SettingsSection {
  return shownWorkspaceSettingsSection(settingsSections, section, isOwner, hosting);
}
