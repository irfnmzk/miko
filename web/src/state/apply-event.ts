import type { Event } from "~/api/types";
import {
  EventBotChanged,
  EventBotRemoved,
  EventComputersChanged,
  EventConnectionsChanged,
  EventHarnessesChanged,
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventMembersChanged,
  EventUsageChanged,
  EventRoutinesChanged,
  EventWatchersChanged,
  EventSectionsChanged,
  EventSessionChanged,
  EventTasksChanged,
  EventVaultChanged,
} from "~/api/types";
import { removeBotFromStore, upsertBot } from "~/state/bots-store";
import { refreshEndpointModelsIfLoaded } from "~/state/endpoint-models-store";
import { loadHarnesses } from "~/state/harnesses-store";
import { replaceRoutines } from "~/state/routines-store";
import { replaceTasks } from "~/state/tasks-store";
import { replaceWatchers } from "~/state/watchers-store";
import { replaceSections } from "~/state/sections-store";
import {
  refreshComputers,
  refreshConnections,
  refreshMe,
  refreshMembers,
  refreshVault,
} from "~/state/sync";
import { appendItemText, updateItem, upsertItem, upsertSession } from "~/state/sessions-store";

function applyItemEvent(event: Event) {
  if (event.type === EventItemAdded && event.item) {
    upsertItem(event.item);
    return;
  }
  if (event.type === EventItemUpdated && event.item) {
    updateItem(event.item);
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

function applyRoutinesEvent(event: Event) {
  if (event.type === EventRoutinesChanged && event.botId) {
    replaceRoutines(event.botId, event.routines ?? []);
  }
  if (event.type === EventWatchersChanged && event.botId) {
    replaceWatchers(event.botId, event.watchers ?? []);
  }
  if (event.type === EventTasksChanged && event.botId) {
    replaceTasks(event.botId, event.tasks ?? []);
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
  if (event.type === EventMembersChanged) {
    void refreshMembers();
    void refreshMe();
  }
  if (event.type === EventUsageChanged) void refreshMe();
  if (event.type === EventVaultChanged) void refreshVault();
  if (event.type === EventHarnessesChanged) {
    void loadHarnesses();
    refreshEndpointModelsIfLoaded();
  }
}

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  applyItemEvent(event);
  applyBotEvent(event);
  applyRoutinesEvent(event);
  applySectionsEvent(event);
  applyConnectionsEvent(event);
}
