import { useEffect } from "react";

import type { Message, Session } from "~/api/types";
import { useSessionsStore } from "~/state/sessions-store";
import { refreshMessages } from "~/state/sync";

const noMessages: Message[] = [];

export interface SessionChat {
  session: Session | null;
  messages: Message[];
  messagesLoaded: boolean;
  streamingText: string;
  error: string | null;
}

export function useSessionChat(sessionId: string): SessionChat {
  const session = useSessionsStore(
    (state) => state.sessions.find((candidate) => candidate.id === sessionId) ?? null,
  );
  const loadedMessages = useSessionsStore((state) => state.messagesBySession[sessionId]);
  const streamingText = useSessionsStore((state) => state.streamingTextBySession[sessionId] ?? "");
  const error = useSessionsStore((state) => state.errorBySession[sessionId] ?? null);

  useEffect(() => {
    refreshMessages(sessionId).catch((loadError: unknown) => {
      console.error("Could not load messages.", loadError);
    });
  }, [sessionId]);

  return {
    session,
    messages: loadedMessages ?? noMessages,
    messagesLoaded: loadedMessages !== undefined,
    streamingText,
    error,
  };
}
