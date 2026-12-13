import { listMessages, listProjects, listSessions } from "~/api/client";
import { replaceProjects } from "~/state/projects-store";
import { loadedMessageSessionIds, replaceMessages, replaceSessions } from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshProjects() {
  replaceProjects(await listProjects());
}

export async function refreshMessages(sessionId: string) {
  replaceMessages(sessionId, await listMessages(sessionId));
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshProjects(),
    ...loadedMessageSessionIds().map(refreshMessages),
  ]);
}
