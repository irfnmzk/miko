import type { Event, Group } from "~/api/types";
import {
  EventBotChanged,
  EventBotRemoved,
  EventComputersChanged,
  EventConnectionsChanged,
  EventGroupChanged,
  EventGroupRemoved,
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
  EventGroupTasksChanged,
  EventVaultChanged,
} from "~/api/types";
import { removeBotFromStore, upsertBot, useBotsStore } from "~/state/bots-store";
import { refreshEndpointModelsIfLoaded } from "~/state/endpoint-models-store";
import { removeGroupFromStore, upsertGroup } from "~/state/groups-store";
import { loadHarnesses } from "~/state/harnesses-store";
import { replaceRoutines } from "~/state/routines-store";
import { replaceGroupTasks, replaceTasks } from "~/state/tasks-store";
import { replaceWatchers } from "~/state/watchers-store";
import { hasMember } from "~/state/members-store";
import { replaceSections } from "~/state/sections-store";
import {
  refreshBots,
  refreshComputers,
  refreshConnections,
  refreshMe,
  refreshMembers,
  refreshVault,
} from "~/state/sync";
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

function refreshUnknownParticipants(group: Group) {
  const bots = useBotsStore.getState().bots;
  if (group.botIds.some((botId) => !bots.some((bot) => bot.id === botId))) void refreshBots();
  if (group.peopleIds.some((memberId) => !hasMember(memberId))) void refreshMembers();
}

function applyGroupEvent(event: Event) {
  if (event.type === EventGroupChanged && event.group) {
    upsertGroup(event.group);
    refreshUnknownParticipants(event.group);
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
  if (event.type === EventTasksChanged && event.botId) {
    replaceTasks(event.botId, event.tasks ?? []);
  }
  if (event.type === EventGroupTasksChanged && event.groupId) {
    replaceGroupTasks(event.groupId, event.tasks ?? []);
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
  applyGroupEvent(event);
  applyRoutinesEvent(event);
  applySectionsEvent(event);
  applyConnectionsEvent(event);
}
