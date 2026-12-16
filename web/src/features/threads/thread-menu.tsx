import { Link } from "@tanstack/react-router";
import { Menu } from "@base-ui/react/menu";
import { CheckIcon, ChevronDownIcon, ChevronRightIcon } from "lucide-react";

import type { Bot, Thread } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { isActiveThread } from "~/features/threads/thread-status";
import { useThreadActions } from "~/features/threads/use-thread-actions";

function ThreadTitle({ title }: { title: string }) {
  return (
    <h2 className="min-w-0 truncate text-heading text-foreground" dir="auto">
      {title}
    </h2>
  );
}

export function ThreadMenu({ bot, thread }: { bot: Bot; thread: Thread }) {
  const actions = useThreadActions(thread);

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
      {isActiveThread(thread) ? (
        <Menu.Root>
          <Menu.Trigger
            aria-label={`${thread.title} menu`}
            className="flex min-w-0 cursor-pointer items-center gap-1.5 rounded-lg py-1.5 pr-2 pl-1.5 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring data-popup-open:bg-accent"
          >
            <ThreadTitle title={thread.title} />
            <ChevronDownIcon className="size-4 shrink-0 text-muted-foreground" />
          </Menu.Trigger>
          <MenuPopup align="center">
            <MenuItem disabled={actions.finishing} onClick={() => void actions.finish()}>
              <CheckIcon />
              Finish thread
            </MenuItem>
          </MenuPopup>
        </Menu.Root>
      ) : (
        <div className="min-w-0 px-1.5">
          <ThreadTitle title={thread.title} />
        </div>
      )}
    </div>
  );
}
