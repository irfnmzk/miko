import type { ReactNode } from "react";

import { botBubbleClassName, botBubbleTextClassName } from "~/features/chat/bot-bubble-classes";
import { MessageSpeaker } from "~/features/chat/message-speaker";
import { cn } from "~/lib/utils";
import { useGroupOfSession } from "~/state/groups-store";

export function CardShell({
  label,
  kind,
  text,
  botId,
  sessionId,
  settled,
  children,
}: {
  label: string;
  kind: string;
  text: string;
  botId: string;
  sessionId: string;
  settled: boolean;
  children: ReactNode;
}) {
  const inGroup = useGroupOfSession(sessionId) !== null;
  return (
    <div
      role="group"
      aria-label={label}
      className="flex min-w-0 flex-col items-start gap-1"
      data-card-kind={kind}
      data-card-settled={settled || undefined}
    >
      {inGroup && botId ? <MessageSpeaker botId={botId} /> : null}
      <div className={cn(botBubbleClassName, "flex flex-col gap-2.5 py-2.5")}>
        <p className={cn(botBubbleTextClassName, "select-text")}>{text}</p>
        {children}
      </div>
    </div>
  );
}
