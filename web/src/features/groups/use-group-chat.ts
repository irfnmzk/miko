import type { Group } from "~/api/types";
import { useSessionChat } from "~/features/chat/use-session-chat";
import { membersOf } from "~/features/groups/group-members";
import { useBotsStore } from "~/state/bots-store";
import { useSessionsStore } from "~/state/sessions-store";

export function useGroupChat(group: Group) {
  const chat = useSessionChat(group.sessionId);
  const session = useSessionsStore((state) => state.botSessions[group.sessionId] ?? null);
  const bots = useBotsStore((state) => state.bots);
  return { ...chat, session, members: membersOf(group, bots) };
}
