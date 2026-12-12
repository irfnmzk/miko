import { type FormEvent, type KeyboardEvent, useState } from "react";

import { ApiError, sendMessage } from "~/api/client";
import { addMessage, clearSessionError, setSessionError } from "~/state/sessions-store";

function describeSendFailure(error: unknown): string {
  if (error instanceof ApiError && error.status === 409) return "A turn is already running.";
  if (error instanceof Error) return error.message;
  return "Could not send the message.";
}

function isPlainEnter(event: KeyboardEvent<HTMLTextAreaElement>): boolean {
  if (event.nativeEvent.isComposing) return false;
  return event.key === "Enter" && !event.shiftKey && !event.altKey;
}

export function useChatComposer(sessionId: string, running: boolean) {
  const [text, setText] = useState("");
  const [sending, setSending] = useState(false);
  const canSend = !running && !sending && text.trim().length > 0;

  async function submit() {
    if (!canSend) return;
    const draft = text;
    setSending(true);
    setText("");
    clearSessionError(sessionId);
    try {
      addMessage(await sendMessage(sessionId, draft));
    } catch (error) {
      setText((current) => (current.length === 0 ? draft : current));
      setSessionError(sessionId, describeSendFailure(error));
    } finally {
      setSending(false);
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void submit();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (!isPlainEnter(event)) return;
    event.preventDefault();
    void submit();
  }

  return { text, setText, sending, canSend, handleSubmit, handleKeyDown };
}
