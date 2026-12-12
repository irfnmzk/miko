import { listMessages, listSessions } from "~/api/client";
import { loadedMessageSessionIds, replaceMessages, replaceSessions } from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshMessages(sessionId: string) {
  replaceMessages(sessionId, await listMessages(sessionId));
}

export async function refreshEverything() {
  await Promise.all([refreshSessions(), ...loadedMessageSessionIds().map(refreshMessages)]);
}
