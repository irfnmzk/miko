import { ComposerForm } from "~/features/chat/composer-form";
import { useChatComposer } from "~/features/chat/use-chat-composer";

export function ChatComposer({ sessionId, running }: { sessionId: string; running: boolean }) {
  const composer = useChatComposer(sessionId, running);

  return (
    <ComposerForm
      text={composer.text}
      onTextChange={composer.setText}
      onKeyDown={composer.handleKeyDown}
      onSubmit={composer.handleSubmit}
      canSend={composer.canSend}
      sending={composer.sending}
    />
  );
}
