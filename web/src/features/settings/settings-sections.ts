import {
  CircleUserIcon,
  InfoIcon,
  KeyRoundIcon,
  LaptopIcon,
  type LucideIcon,
  PaletteIcon,
  PlugIcon,
  ServerIcon,
  UsersIcon,
  VaultIcon,
} from "lucide-react";

import type { SettingsSection } from "~/state/settings-store";

export interface SettingsSectionEntry {
  section: SettingsSection;
  label: string;
  icon: LucideIcon;
  ownerOnly: boolean;
}

export const settingsSections: SettingsSectionEntry[] = [
  { section: "account", label: "Account", icon: CircleUserIcon, ownerOnly: false },
  { section: "members", label: "Members", icon: UsersIcon, ownerOnly: true },
  { section: "connections", label: "Connections", icon: PlugIcon, ownerOnly: false },
  { section: "vault", label: "Vault", icon: VaultIcon, ownerOnly: false },
  { section: "computers", label: "Computers", icon: ServerIcon, ownerOnly: false },
  { section: "providers", label: "Providers", icon: KeyRoundIcon, ownerOnly: true },
  { section: "devices", label: "Devices", icon: LaptopIcon, ownerOnly: false },
  { section: "appearance", label: "Appearance", icon: PaletteIcon, ownerOnly: false },
  { section: "about", label: "About", icon: InfoIcon, ownerOnly: false },
];

export function visibleSettingsSections(isOwner: boolean): SettingsSectionEntry[] {
  return settingsSections.filter((entry) => isOwner || !entry.ownerOnly);
}

export function shownSection(section: SettingsSection, isOwner: boolean): SettingsSection {
  const visible = visibleSettingsSections(isOwner).some((entry) => entry.section === section);
  return visible ? section : "account";
}
