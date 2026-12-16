import type { Event } from "~/api/types";
import {
  EventBotChanged,
  EventBotRemoved,
  EventComputersChanged,
  EventConnectionsChanged,
  EventGroupChanged,
  EventGroupRemoved,
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventRoutinesChanged,
  EventWatchersChanged,
  EventSectionsChanged,
  EventSessionChanged,
} from "~/api/types";
import { removeBotFromStore, upsertBot } from "~/state/bots-store";
import { removeGroupFromStore, upsertGroup } from "~/state/groups-store";
import { replaceRoutines } from "~/state/routines-store";
import { replaceWatchers } from "~/state/watchers-store";
import { replaceSections } from "~/state/sections-store";
import { refreshComputers, refreshConnections } from "~/state/sync";
import { appendItemText, upsertItem, upsertSession } from "~/state/sessions-store";

function applyItemEvent(event: Event) {
  const isItemChange = event.type === EventItemAdded || event.type === EventItemUpdated;
  if (isItemChange && event.item) {
    upsertItem(event.item);
    return;
  }
  if (event.type === EventItemDelta && event.sessionId && event.itemId && event.text) {
    appendItemText(event.sessionId, event.itemId, event.text);
  }
}

function applyBotEvent(event: Event) {
  if (event.type === EventBotChanged && event.bot) {
    upsertBot(event.bot);
    return;
  }
  if (event.type === EventBotRemoved && event.bot) {
    removeBotFromStore(event.bot.id);
  }
}

function applyGroupEvent(event: Event) {
  if (event.type === EventGroupChanged && event.group) {
    upsertGroup(event.group);
    return;
  }
  if (event.type === EventGroupRemoved && event.groupId) {
    removeGroupFromStore(event.groupId);
  }
}

function applyRoutinesEvent(event: Event) {
  if (event.type === EventRoutinesChanged && event.botId) {
    replaceRoutines(event.botId, event.routines ?? []);
  }
  if (event.type === EventWatchersChanged && event.botId) {
    replaceWatchers(event.botId, event.watchers ?? []);
  }
}

function applySectionsEvent(event: Event) {
  if (event.type === EventSectionsChanged) {
    replaceSections(event.sections ?? []);
  }
}

function applyConnectionsEvent(event: Event) {
  if (event.type === EventConnectionsChanged) void refreshConnections();
  if (event.type === EventComputersChanged) void refreshComputers();
}

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  applyItemEvent(event);
  applyBotEvent(event);
  applyGroupEvent(event);
  applyRoutinesEvent(event);
  applySectionsEvent(event);
  applyConnectionsEvent(event);
}
