import { useNavigate } from "@tanstack/react-router";
import { type FormEvent, type KeyboardEvent, useState } from "react";

import { createSession, describeError, sendMessage } from "~/api/client";
import { isPlainEnter } from "~/features/chat/composer-key";
import {
  createSessionRequest,
  draftBlocker,
  type DraftWorkspace,
} from "~/features/drafts/draft-workspace";
import { deleteDraft, type Draft, updateDraft } from "~/state/drafts-store";
import { addMessage, setSessionError, upsertSession } from "~/state/sessions-store";

async function sendFirstMessage(sessionId: string, text: string) {
  try {
    addMessage(await sendMessage(sessionId, text));
  } catch (error) {
    setSessionError(sessionId, describeError(error, "Could not send the message."));
  }
}

export function useDraftComposer(draft: Draft, workspace: DraftWorkspace) {
  const navigate = useNavigate();
  const [sending, setSending] = useState(false);
  const canSend = !sending && draft.text.trim().length > 0;

  async function startSession() {
    const session = await createSession(createSessionRequest(draft, workspace));
    upsertSession(session);
    await sendFirstMessage(session.id, draft.text);
    deleteDraft(draft.id);
    await navigate({ to: "/sessions/$sessionId", params: { sessionId: session.id } });
  }

  async function submit() {
    if (!canSend) return;
    const blocker = draftBlocker(draft, workspace);
    if (blocker !== null) {
      updateDraft(draft.id, { error: blocker });
      return;
    }
    setSending(true);
    updateDraft(draft.id, { error: null });
    try {
      await startSession();
    } catch (error) {
      updateDraft(draft.id, { error: describeError(error, "Could not start the session.") });
    } finally {
      setSending(false);
    }
  }

  return {
    sending,
    canSend,
    changeText: (text: string) => updateDraft(draft.id, { text }),
    handleSubmit: (event: FormEvent<HTMLFormElement>) => {
      event.preventDefault();
      void submit();
    },
    handleKeyDown: (event: KeyboardEvent<HTMLTextAreaElement>) => {
      if (!isPlainEnter(event)) return;
      event.preventDefault();
      void submit();
    },
  };
}
