import type { Session } from "~/api/types";
import { SessionRow } from "~/features/sidebar/session-row";
import { SidebarSectionHeader } from "~/features/sidebar/sidebar-section-header";
import type { SessionSections } from "~/features/sidebar/session-sections";

interface SessionListProps {
  sections: SessionSections;
  activeSessionId: string | null;
  nowMs: number;
  isSearching: boolean;
  workingExpanded: boolean;
  onToggleWorking: () => void;
}

function renderRows(sessions: Session[], activeSessionId: string | null, nowMs: number) {
  return sessions.map((session) => (
    <SessionRow
      key={session.id}
      session={session}
      isActive={session.id === activeSessionId}
      nowMs={nowMs}
    />
  ));
}

export function SessionList({
  sections,
  activeSessionId,
  nowMs,
  isSearching,
  workingExpanded,
  onToggleWorking,
}: SessionListProps) {
  const total = sections.activeSessions.length + sections.workingSessions.length;
  if (total === 0) {
    return (
      <p role="status" className="px-2 py-6 text-center text-xs text-sidebar-muted-foreground">
        {isSearching ? "No sessions found" : "No sessions yet"}
      </p>
    );
  }
  return (
    <ul role="presentation" className="relative flex flex-1 flex-col gap-px">
      {renderRows(sections.activeSessions, activeSessionId, nowMs)}
      {sections.workingSessions.length > 0 ? (
        <SidebarSectionHeader
          className="mt-auto"
          label="Working"
          count={sections.workingSessions.length}
          expanded={workingExpanded}
          onToggle={onToggleWorking}
        />
      ) : null}
      {renderRows(sections.visibleWorkingSessions, activeSessionId, nowMs)}
    </ul>
  );
}
