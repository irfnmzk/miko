import { useNavigate } from "@tanstack/react-router";

import { useActiveSessionId } from "~/features/sidebar/use-active-session-id";
import { createDraft } from "~/state/drafts-store";
import { useSessionsStore } from "~/state/sessions-store";

export function useOpenDraft() {
  const navigate = useNavigate();
  const activeSessionId = useActiveSessionId();
  const activeProjectId = useSessionsStore(
    (state) => state.sessions.find((session) => session.id === activeSessionId)?.projectId ?? "",
  );

  return function openDraft() {
    const draftId = crypto.randomUUID();
    createDraft(draftId, activeProjectId);
    void navigate({ to: "/build/new/$draftId", params: { draftId } });
  };
}
