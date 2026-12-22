import { memo } from "react";

import type { Bot, Item, Session } from "~/api/types";
import { BackgroundDrawer } from "~/features/background/background-drawer";
import { ComposerComputerPicker } from "~/features/bots/composer-computer-picker";
import { movingPlaceholder } from "~/features/bots/move-text";
import { canUseBotSessionOptions } from "~/features/chat/chat-composer-access";
import { ComposerForm } from "~/features/chat/composer-form";
import { StopButton } from "~/features/chat/stop-button";
import { useChatComposer } from "~/features/chat/use-chat-composer";
import { useStopTurn } from "~/features/chat/use-stop-turn";
import { sameUserMessages } from "~/features/chat/same-user-messages";
import { useMyId } from "~/state/me-store";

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
  const canUseSessionOptions = canUseBotSessionOptions(bot, useMyId());
  const composer = useChatComposer(
    session,
    sessionId,
    items,
    placeholder !== null,
    canUseSessionOptions,
  );
  const stopTurn = useStopTurn(sessionId, running);
  const background = session?.background ?? [];

  return (
    <ComposerForm
      input={composer.input}
      sessionId={sessionId}
      picker={composer.picker}
      controls={bot ? <ComposerComputerPicker bot={bot} /> : undefined}
      placeholder={placeholder ?? undefined}
      drawer={
        background.length > 0 ? (
          <BackgroundDrawer sessionId={sessionId} commands={background} />
        ) : undefined
      }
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
