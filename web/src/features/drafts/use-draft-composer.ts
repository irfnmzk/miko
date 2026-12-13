import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { createSession, describeError, sendMessage } from "~/api/client";
import type { NewAttachment } from "~/api/types";
import type { HarnessSelection } from "~/features/composer/harness-selection";
import { readImageAttachment } from "~/features/composer/read-image-attachment";
import { type ComposerMessage, useComposerInput } from "~/features/composer/use-composer-input";
import { useDraftModelPicker } from "~/features/composer/use-draft-model-picker";
import {
  createSessionRequest,
  draftBlocker,
  type DraftWorkspace,
} from "~/features/drafts/draft-workspace";
import { deleteDraft, type Draft, updateDraft } from "~/state/drafts-store";
import { setSessionError, upsertItem, upsertSession } from "~/state/sessions-store";

async function sendFirstMessage(sessionId: string, text: string, attachments: NewAttachment[]) {
  try {
    upsertItem(await sendMessage(sessionId, text, attachments));
  } catch (error) {
    setSessionError(sessionId, describeError(error, "Could not send the message."));
  }
}

export function useDraftComposer(draft: Draft, workspace: DraftWorkspace) {
  const navigate = useNavigate();
  const [starting, setStarting] = useState(false);
  const model = useDraftModelPicker(draft);

  async function startSession(message: ComposerMessage, selection: HarnessSelection | null) {
    const attachments = await Promise.all(message.images.map(readImageAttachment));
    const session = await createSession(createSessionRequest(draft, workspace, selection));
    upsertSession(session);
    await sendFirstMessage(session.id, message.text, attachments);
    deleteDraft(draft.id);
    await navigate({ to: "/sessions/$sessionId", params: { sessionId: session.id } });
  }

  async function submit(message: ComposerMessage): Promise<boolean> {
    const blocker = draftBlocker(draft, workspace);
    if (blocker !== null) {
      updateDraft(draft.id, { error: blocker });
      return false;
    }
    setStarting(true);
    updateDraft(draft.id, { error: null });
    try {
      await startSession(message, model.selection);
      return true;
    } catch (error) {
      updateDraft(draft.id, { error: describeError(error, "Could not start the session.") });
      return false;
    } finally {
      setStarting(false);
    }
  }

  const input = useComposerInput({
    sessionId: null,
    initialContent: draft.content,
    slashCommands: [],
    historyEntries: [],
    blocked: starting,
    onSubmit: submit,
    onRunCommand: async () => false,
    onError: (error) => updateDraft(draft.id, { error }),
    onContentChange: (change) =>
      updateDraft(draft.id, { content: change.content, text: change.text }),
  });

  return { input, picker: model.picker };
}
