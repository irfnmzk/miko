import {
  EventBotChanged,
  EventBotRemoved,
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventRoutinesChanged,
  EventSectionsChanged,
  EventSessionChanged,
  EventTasksChanged,
  EventVaultChanged,
  EventWatchersChanged,
  type Event,
} from "~/api/types";

import {
  appendItemText,
  removeBot,
  refreshVault,
  replaceRoutines,
  replaceSections,
  replaceTasks,
  replaceWatchers,
  upsertBot,
  updateItem,
  upsertItem,
  upsertSession,
} from "@/live/live-store";

function applyItemEvent(server: string, event: Event): void {
  if (event.type === EventItemAdded && event.item) {
    upsertItem(server, event.item);
    return;
  }
  if (event.type === EventItemUpdated && event.item) {
    updateItem(server, event.item);
    return;
  }
  if (event.type === EventItemDelta && event.sessionId && event.itemId && event.text) {
    appendItemText(server, event.sessionId, event.itemId, event.text);
  }
}

function applyBotEvent(server: string, event: Event): void {
  if (event.type === EventBotChanged && event.bot) upsertBot(server, event.bot);
  if (event.type === EventBotRemoved && event.bot) removeBot(server, event.bot.id);
}

export function applyEvent(server: string, event: Event): void {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(server, event.session);
    return;
  }
  if (event.type === EventSectionsChanged) {
    replaceSections(server, event.sections ?? []);
    return;
  }
  if (event.type === EventRoutinesChanged && event.botId) {
    replaceRoutines(server, event.botId, event.routines ?? []);
    return;
  }
  if (event.type === EventWatchersChanged && event.botId) {
    replaceWatchers(server, event.botId, event.watchers ?? []);
    return;
  }
  if (event.type === EventVaultChanged) {
    refreshVault(server);
    return;
  }
  if (event.type === EventTasksChanged && event.botId) {
    replaceTasks(server, event.botId, event.tasks ?? []);
    return;
  }
  applyItemEvent(server, event);
  applyBotEvent(server, event);
}
