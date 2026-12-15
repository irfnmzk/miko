import type { SettingsSection } from "~/state/settings-store";

export interface Crumb {
  label: string;
  target: "root" | "section" | null;
}

const sectionLabels: Record<SettingsSection, string> = {
  connections: "Connections",
  computers: "Computers",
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
