import { ComposerForm } from "~/features/chat/composer-form";
import { StopButton } from "~/features/chat/stop-button";
import { useChatComposer } from "~/features/chat/use-chat-composer";
import { useStopTurn } from "~/features/chat/use-stop-turn";

export function ChatComposer({ sessionId, running }: { sessionId: string; running: boolean }) {
  const composer = useChatComposer(sessionId, running);
  const stopTurn = useStopTurn(sessionId, running);

  return (
    <ComposerForm
      text={composer.text}
      onTextChange={composer.setText}
      onKeyDown={composer.handleKeyDown}
      onSubmit={composer.handleSubmit}
      canSend={composer.canSend}
      sending={composer.sending}
      primaryAction={
        running ? (
          <StopButton stopping={stopTurn.stopping} onStop={() => void stopTurn.stop()} />
        ) : undefined
      }
    />
  );
}
