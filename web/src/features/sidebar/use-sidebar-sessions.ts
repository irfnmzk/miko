import { useState } from "react";

import { useActiveSessionId } from "~/features/sidebar/use-active-session-id";
import { splitSessionSections } from "~/features/sidebar/session-sections";
import { useSessionsStore } from "~/state/sessions-store";

export function useSidebarSessions() {
  const sessions = useSessionsStore((state) => state.sessions);
  const activeSessionId = useActiveSessionId();
  const [query, setQuery] = useState("");
  const [workingExpanded, setWorkingExpanded] = useState(false);
  const sections = splitSessionSections({ sessions, query, workingExpanded, activeSessionId });

  return {
    sections,
    activeSessionId,
    query,
    setQuery,
    workingExpanded,
    toggleWorking: () => setWorkingExpanded((expanded) => !expanded),
  };
}
