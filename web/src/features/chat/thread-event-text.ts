import type { ThreadMention } from "~/api/types";
import {
  ThreadEventClosed,
  ThreadEventNote,
  ThreadEventReady,
  ThreadEventRequest,
  ThreadEventStarted,
} from "~/api/types";

export function threadEventVerb(thread: ThreadMention): string {
  if (thread.event === ThreadEventRequest) return "was asked";
  if (thread.event === ThreadEventStarted) return "started";
  if (thread.event === ThreadEventReady) return "is ready";
  if (thread.event === ThreadEventClosed) return "was closed";
  if (thread.event === ThreadEventNote) return "sent a note";
  return "finished";
}
