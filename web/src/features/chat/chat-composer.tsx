import type { Item, Session } from "~/api/types";
import { ComposerForm } from "~/features/chat/composer-form";
import { StopButton } from "~/features/chat/stop-button";
import { useChatComposer } from "~/features/chat/use-chat-composer";
import { useStopTurn } from "~/features/chat/use-stop-turn";

export function ChatComposer({
  sessionId,
  session,
  items,
}: {
  sessionId: string;
  session: Session | null;
  items: Item[];
}) {
  const running = session?.running ?? false;
  const composer = useChatComposer(session, sessionId, items);
  const stopTurn = useStopTurn(sessionId, running);

  return (
    <ComposerForm
      input={composer.input}
      sessionId={sessionId}
      picker={composer.picker}
      primaryAction={
        running ? (
          <StopButton stopping={stopTurn.stopping} onStop={() => void stopTurn.stop()} />
        ) : undefined
      }
    />
  );
}
