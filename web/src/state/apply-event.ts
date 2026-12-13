import type { Event, Message } from "~/api/types";
import {
  EventMessageAdded,
  EventMessageDelta,
  EventProjectChanged,
  EventProjectRemoved,
  EventSessionChanged,
  EventTurnFailed,
} from "~/api/types";
import { removeProjectFromStore, upsertProject } from "~/state/projects-store";
import {
  addMessage,
  appendStreamingText,
  clearStreamingText,
  detachSessionsFromProject,
  setSessionError,
  upsertSession,
} from "~/state/sessions-store";

function applyMessageAdded(message: Message) {
  addMessage(message);
  if (message.role === "assistant") clearStreamingText(message.sessionId);
}

function applyTurnFailed(sessionId: string, error: string) {
  clearStreamingText(sessionId);
  setSessionError(sessionId, error);
}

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

function applySessionEvent(event: Event, sessionId: string) {
  if (event.type === EventMessageDelta && event.text) {
    appendStreamingText(sessionId, event.text);
    return;
  }
  if (event.type === EventTurnFailed) {
    applyTurnFailed(sessionId, event.error ?? "The turn failed.");
  }
}

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  if (event.type === EventMessageAdded && event.message) {
    applyMessageAdded(event.message);
    return;
  }
  applyProjectEvent(event);
  if (event.sessionId) applySessionEvent(event, event.sessionId);
}
