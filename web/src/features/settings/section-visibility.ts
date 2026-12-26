import type { Hosting } from "~/api/types";

export type WorkspaceSettingsSection =
  | "account"
  | "members"
  | "connections"
  | "vault"
  | "computers"
  | "harnesses"
  | "devices"
  | "appearance"
  | "about";

export interface SettingsVisibilityEntry {
  section: WorkspaceSettingsSection;
  ownerOnly: boolean;
  allowedBy?: "members" | "devices";
}

function isVisible(entry: SettingsVisibilityEntry, isOwner: boolean, hosting: Hosting): boolean {
  return (
    (isOwner || !entry.ownerOnly) && (entry.allowedBy === undefined || hosting[entry.allowedBy])
  );
}

export function visibleWorkspaceSettingsSections<Entry extends SettingsVisibilityEntry>(
  sections: readonly Entry[],
  isOwner: boolean,
  hosting: Hosting,
): Entry[] {
  return sections.filter((entry) => isVisible(entry, isOwner, hosting));
}

export function shownWorkspaceSettingsSection<Entry extends SettingsVisibilityEntry>(
  sections: readonly Entry[],
  section: Entry["section"],
  isOwner: boolean,
  hosting: Hosting,
): Entry["section"] {
  const shown = visibleWorkspaceSettingsSections(sections, isOwner, hosting).find(
    (entry) => entry.section === section,
  );
  const account = sections.find((entry) => entry.section === "account");
  return shown?.section ?? account?.section ?? section;
}
