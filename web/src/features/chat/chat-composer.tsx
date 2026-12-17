import { memo } from "react";

import type { Bot, Item, Session } from "~/api/types";
import { ComposerComputerPicker } from "~/features/bots/composer-computer-picker";
import { movingPlaceholder } from "~/features/bots/move-text";
import { ComposerForm } from "~/features/chat/composer-form";
import { StopButton } from "~/features/chat/stop-button";
import { useChatComposer } from "~/features/chat/use-chat-composer";
import { useStopTurn } from "~/features/chat/use-stop-turn";
import { sameUserMessages } from "~/features/chat/same-user-messages";

function ChatComposerBody({
  sessionId,
  session,
  items,
  bot,
}: {
  sessionId: string;
  session: Session | null;
  items: Item[];
  bot?: Bot;
}) {
  const running = session?.running ?? false;
  const placeholder = bot ? movingPlaceholder(bot) : null;
  const composer = useChatComposer(session, sessionId, items, placeholder !== null);
  const stopTurn = useStopTurn(sessionId, running);

  return (
    <ComposerForm
      input={composer.input}
      sessionId={sessionId}
      picker={composer.picker}
      controls={bot ? <ComposerComputerPicker bot={bot} /> : undefined}
      placeholder={placeholder ?? undefined}
      primaryAction={
        running && !composer.input.canSend ? (
          <StopButton stopping={stopTurn.stopping} onStop={() => void stopTurn.stop()} />
        ) : undefined
      }
    />
  );
}

interface ChatComposerProps {
  sessionId: string;
  session: Session | null;
  items: Item[];
  bot?: Bot;
}

function sameComposerInput(previous: ChatComposerProps, next: ChatComposerProps): boolean {
  return (
    previous.sessionId === next.sessionId &&
    previous.session === next.session &&
    previous.bot === next.bot &&
    sameUserMessages(previous.items, next.items)
  );
}

export const ChatComposer = memo(ChatComposerBody, sameComposerInput);
