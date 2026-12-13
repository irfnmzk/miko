import type { Event } from "~/api/types";
import {
  EventItemAdded,
  EventItemDelta,
  EventItemUpdated,
  EventProjectChanged,
  EventProjectRemoved,
  EventSessionChanged,
} from "~/api/types";
import { removeProjectFromStore, upsertProject } from "~/state/projects-store";
import {
  appendItemText,
  detachSessionsFromProject,
  upsertItem,
  upsertSession,
} from "~/state/sessions-store";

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

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  applyItemEvent(event);
  applyProjectEvent(event);
}
