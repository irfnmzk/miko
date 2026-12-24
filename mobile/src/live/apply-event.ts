import {
  EventBotChanged,
  EventBotRemoved,
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventSectionsChanged,
  EventSessionChanged,
  EventTasksChanged,
  type Event,
} from "~/api/types";

import {
  appendItemText,
  removeBot,
  replaceSections,
  replaceTasks,
  upsertBot,
  upsertItem,
  upsertSession,
} from "@/live/live-store";

function applyItemEvent(server: string, event: Event): void {
  const isItemChange = event.type === EventItemAdded || event.type === EventItemUpdated;
  if (isItemChange && event.item) {
    upsertItem(server, event.item);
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
  if (event.type === EventTasksChanged && event.botId) {
    replaceTasks(server, event.botId, event.tasks ?? []);
    return;
  }
  applyItemEvent(server, event);
  applyBotEvent(server, event);
}
