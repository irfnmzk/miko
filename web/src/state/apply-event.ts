import type { Event, Message } from "~/api/types";
import {
  EventMessageAdded,
  EventMessageDelta,
  EventSessionChanged,
  EventTurnFailed,
} from "~/api/types";
import {
  addMessage,
  appendStreamingText,
  clearStreamingText,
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

export function applyEvent(event: Event) {
  if (event.type === EventSessionChanged && event.session) {
    upsertSession(event.session);
    return;
  }
  if (event.type === EventMessageAdded && event.message) {
    applyMessageAdded(event.message);
    return;
  }
  if (event.type === EventMessageDelta && event.text) {
    appendStreamingText(event.sessionId, event.text);
    return;
  }
  if (event.type === EventTurnFailed) {
    applyTurnFailed(event.sessionId, event.error ?? "The turn failed.");
  }
}
