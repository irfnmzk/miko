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
  providers: "Providers",
  devices: "Devices",
  appearance: "Appearance",
  about: "About",
};

export function settingsCrumbs(
  section: SettingsSection,
  connection: { title: string } | undefined,
): Crumb[] {
  const crumbs: Crumb[] = [{ label: "Settings", target: null }];
  crumbs.push({
    label: sectionLabels[section],
    target: connection === undefined ? null : "section",
  });
  if (connection !== undefined) crumbs.push({ label: connection.title, target: null });
  return crumbs;
}

export interface PhoneHeading {
  title: string;
  backLabel: string;
  backTo: "list" | "section";
}

export function phoneHeading(
  section: SettingsSection,
  connection: { title: string } | undefined,
): PhoneHeading {
  if (connection !== undefined) {
    return { title: connection.title, backLabel: sectionLabels[section], backTo: "section" };
  }
  return { title: sectionLabels[section], backLabel: "Settings", backTo: "list" };
}
