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
  icon,
  note,
  trailing,
  wide = false,
  children,
}: {
  label: string;
  kind: string;
  text: string;
  botId: string;
  sessionId: string;
  settled: boolean;
  icon?: ReactNode;
  note?: string;
  trailing?: ReactNode;
  wide?: boolean;
  children?: ReactNode;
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
      <div
        className={cn(
          botBubbleClassName,
          "flex flex-col gap-2.5 py-2.5",
          wide && "max-sm:w-full max-sm:max-w-full",
        )}
      >
        <div className="flex min-w-0 flex-wrap items-center gap-x-6 gap-y-2.5">
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <p className={cn(botBubbleTextClassName, "flex items-center gap-2 select-text")}>
              {icon}
              <span className="min-w-0">{text}</span>
            </p>
            {note ? <p className="text-xs text-muted-foreground select-text">{note}</p> : null}
          </div>
          {trailing}
        </div>
        {children}
      </div>
    </div>
  );
}
