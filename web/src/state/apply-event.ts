import type { Event } from "~/api/types";
import {
  EventBotChanged,
  EventBotRemoved,
  EventGroupChanged,
  EventGroupRemoved,
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventProjectChanged,
  EventProjectRemoved,
  EventRoutinesChanged,
  EventSessionChanged,
  EventTerminalChanged,
  EventTerminalRemoved,
} from "~/api/types";
import { removeBotFromStore, upsertBot } from "~/state/bots-store";
import { removeGroupFromStore, upsertGroup } from "~/state/groups-store";
import { removeProjectFromStore, upsertProject } from "~/state/projects-store";
import { replaceRoutines } from "~/state/routines-store";
import {
  appendItemText,
  detachSessionsFromProject,
  upsertItem,
  upsertSession,
} from "~/state/sessions-store";
import { removeTerminal, upsertTerminal } from "~/state/terminal-store";

function applyProjectRemoved(projectId: string) {
  removeProjectFromStore(projectId);
  detachSessionsFromProject(projectId);
}

function applyProjectEvent(event: Event) {
  if (event.type === EventProjectChanged && event.project) {
    upsertProject(event.project);
    return;
  }
  if (event.type === EventProjectRemoved && event.projectId) {
    applyProjectRemoved(event.projectId);
  }
}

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

function applyTerminalEvent(event: Event) {
  if (event.type === EventTerminalChanged && event.terminal) {
    upsertTerminal(event.terminal);
    return;
  }
  if (event.type === EventTerminalRemoved && event.terminal) {
    removeTerminal(event.terminal);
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
}

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  applyItemEvent(event);
  applyProjectEvent(event);
  applyTerminalEvent(event);
  applyBotEvent(event);
  applyGroupEvent(event);
  applyRoutinesEvent(event);
}
