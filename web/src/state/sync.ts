import { listBots, listGroups, listItems, listSessions } from "~/api/client";
import { replaceBots } from "~/state/bots-store";
import { replaceGroups } from "~/state/groups-store";
import { loadedItemSessionIds, replaceItems, replaceSessions } from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshBots() {
  replaceBots(await listBots());
}

export async function refreshGroups() {
  replaceGroups(await listGroups());
}

export async function refreshItems(sessionId: string) {
  replaceItems(sessionId, await listItems(sessionId));
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshBots(),
    refreshGroups(),
    ...loadedItemSessionIds().map(refreshItems),
  ]);
}
