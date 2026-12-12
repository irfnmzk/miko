import type { Session } from "~/api/types";
import { sessionDisplayTitle } from "~/features/sidebar/session-title";

export interface SessionSections {
  activeSessions: Session[];
  workingSessions: Session[];
  visibleWorkingSessions: Session[];
}

function matchesQuery(session: Session, query: string): boolean {
  const normalizedQuery = query.trim().toLowerCase();
  if (normalizedQuery.length === 0) return true;
  return sessionDisplayTitle(session).toLowerCase().includes(normalizedQuery);
}

export function splitSessionSections(input: {
  sessions: Session[];
  query: string;
  workingExpanded: boolean;
  activeSessionId: string | null;
}): SessionSections {
  const matching = input.sessions.filter((session) => matchesQuery(session, input.query));
  const workingSessions = matching.filter((session) => session.running);
  const visibleWorkingSessions = input.workingExpanded
    ? workingSessions
    : workingSessions.filter((session) => session.id === input.activeSessionId);
  return {
    activeSessions: matching.filter((session) => !session.running),
    workingSessions,
    visibleWorkingSessions,
  };
}
