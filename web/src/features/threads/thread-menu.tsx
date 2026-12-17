import { Link } from "@tanstack/react-router";
import { ChevronRightIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { ThreadTitleMenu } from "~/features/threads/thread-title-menu";

export function ThreadMenu({ bot, task }: { bot: Bot; task: Task }) {
  return (
    <div className="pointer-events-auto flex max-w-full min-w-0 items-center gap-1">
      <Link
        to="/bots/$botId"
        params={{ botId: bot.id }}
        aria-label={`Back to ${bot.name}`}
        className="flex shrink-0 items-center gap-2 rounded-lg p-1.5 text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
      >
        <BotAvatar bot={bot} className="size-7" />
        <span className="max-w-32 truncate text-heading" dir="auto">
          {bot.name}
        </span>
      </Link>
      <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
      <ThreadTitleMenu task={task} align="center" />
    </div>
  );
}
