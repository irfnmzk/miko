import { createSection, deleteSection, renameSection, updateGroup } from "~/api/client";
import type { Group, UpdateGroupRequest } from "~/api/types";
import { saveBot } from "~/features/bots/bot-updates";
import type { ChatEntry } from "~/features/chats/chat-list";
import { upsertGroup } from "~/state/groups-store";
import { upsertSection, useSectionsStore } from "~/state/sections-store";
import { startRenamingSection } from "~/state/sidebar-sections-store";

const newSectionName = "New section";

function reportFailure(error: unknown) {
  console.error("Could not update the sidebar.", error);
}

async function saveGroup(groupId: string, change: UpdateGroupRequest): Promise<Group> {
  const updated = await updateGroup(groupId, change);
  upsertGroup(updated);
  return updated;
}

async function placeEntry(entry: ChatEntry, change: { sectionId?: string; pinned?: boolean }) {
  if (entry.kind === "bot") await saveBot(entry.bot.id, change);
  else await saveGroup(entry.group.id, change);
}

export function togglePinnedEntry(entry: ChatEntry) {
  const pinned = entry.kind === "bot" ? entry.bot.pinned : entry.group.pinned;
  placeEntry(entry, { pinned: !pinned }).catch(reportFailure);
}

export function moveEntryToSection(entry: ChatEntry, sectionId: string) {
  placeEntry(entry, { sectionId, pinned: false }).catch(reportFailure);
}

export function moveEntryToNewSection(entry: ChatEntry) {
  createSection(newSectionName)
    .then(async (section) => {
      upsertSection(section);
      await placeEntry(entry, { sectionId: section.id, pinned: false });
      startRenamingSection(section.id);
    })
    .catch(reportFailure);
}

export function renameSidebarSection(sectionId: string, name: string) {
  renameSection(sectionId, name).then(upsertSection).catch(reportFailure);
}

export function deleteSidebarSection(sectionId: string) {
  deleteSection(sectionId)
    .then(() =>
      useSectionsStore.setState((state) => ({
        sections: state.sections.filter((section) => section.id !== sectionId),
      })),
    )
    .catch(reportFailure);
}

export function setBotTag(botId: string, tag: string) {
  saveBot(botId, { label: tag.trim() }).catch(reportFailure);
}
