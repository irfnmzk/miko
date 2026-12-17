import type { SettingsSection } from "~/state/settings-store";

export interface Crumb {
  label: string;
  target: "root" | "section" | null;
}

export const sectionLabels: Record<SettingsSection, string> = {
  account: "Account",
  members: "Members",
  connections: "Connections",
  vault: "Vault",
  computers: "Computers",
  harnesses: "Harnesses",
  devices: "Devices",
  appearance: "Appearance",
  about: "About",
};

export function settingsCrumbs(
  section: SettingsSection,
  detail: { title: string } | undefined,
): Crumb[] {
  const crumbs: Crumb[] = [{ label: "Settings", target: null }];
  crumbs.push({
    label: sectionLabels[section],
    target: detail === undefined ? null : "section",
  });
  if (detail !== undefined) crumbs.push({ label: detail.title, target: null });
  return crumbs;
}

export interface PhoneHeading {
  title: string;
  backLabel: string;
  backTo: "list" | "section";
}

export function phoneHeading(
  section: SettingsSection,
  detail: { title: string } | undefined,
): PhoneHeading {
  if (detail !== undefined) {
    return { title: detail.title, backLabel: sectionLabels[section], backTo: "section" };
  }
  return { title: sectionLabels[section], backLabel: "Settings", backTo: "list" };
}
