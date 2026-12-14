import { CornerDownRightIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { useBot } from "~/state/bots-store";

export function HandoffRow({ item }: { item: Item }) {
  const from = useBot(item.handoff?.fromBotId ?? "");
  const to = useBot(item.handoff?.toBotId ?? "");
  return (
    <div className="flex min-w-0 items-start gap-1.5 px-1 text-xs text-muted-foreground">
      <CornerDownRightIcon aria-hidden className="mt-0.5 size-3.5 shrink-0" />
      <p className="min-w-0 wrap-anywhere" dir="auto">
        <span className="font-medium text-foreground">{from?.name ?? "A bot"}</span> handed off to{" "}
        <span className="font-medium text-foreground">{to?.name ?? "a bot"}</span>: {item.text}
      </p>
    </div>
  );
}
