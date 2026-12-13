import { listItems, listProjects, listSessions } from "~/api/client";
import { replaceProjects } from "~/state/projects-store";
import { loadedItemSessionIds, replaceItems, replaceSessions } from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshProjects() {
  replaceProjects(await listProjects());
}

export async function refreshItems(sessionId: string) {
  replaceItems(sessionId, await listItems(sessionId));
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshProjects(),
    ...loadedItemSessionIds().map(refreshItems),
  ]);
}
