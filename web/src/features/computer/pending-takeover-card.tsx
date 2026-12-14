import { MonitorIcon, MousePointerClickIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { ComputerAwake } from "~/api/types";
import { Button } from "~/components/ui/button";
import { BotComputerPreview } from "~/features/computer/bot-computer-preview";
import { TakeoverAnswerButtons } from "~/features/computer/takeover-answer-buttons";
import { openBotComputer } from "~/state/bot-computer-store";
import { useBotOfSession } from "~/state/bots-store";

export function PendingTakeoverCard({ request }: { request: Item }) {
  const bot = useBotOfSession(request.sessionId);

  return (
    <section
      aria-label="Your bot needs you on its computer"
      className="rounded-lg border border-border bg-card p-3"
      data-takeover-card=""
    >
      <div className="flex items-center gap-2">
        <span className="flex size-6 items-center justify-center rounded-md bg-muted">
          <MonitorIcon aria-hidden className="size-3.5 text-muted-foreground" />
        </span>
        <span className="text-xs font-medium text-muted-foreground">Computer</span>
      </div>
      <p className="mt-2 text-sm font-medium text-foreground">Needs you</p>
      <p className="mt-0.5 text-sm wrap-anywhere text-muted-foreground">{request.text}</p>
      {bot ? (
        <div className="mt-3">
          <BotComputerPreview bot={bot} />
        </div>
      ) : null}
      <div className="mt-3 flex flex-wrap justify-end gap-2">
        <TakeoverAnswerButtons request={request} />
        {bot?.computer === ComputerAwake ? (
          <Button size="compact" onClick={() => openBotComputer(bot.id, true)}>
            <MousePointerClickIcon />
            Take control
          </Button>
        ) : null}
      </div>
    </section>
  );
}
