import { ContextMenu } from "@base-ui/react/context-menu";
import { Link } from "@tanstack/react-router";

import type { Bot } from "~/api/types";
import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotMenuItems } from "~/features/bots/bot-menu-items";
import { BotRowIndicator } from "~/features/bots/bot-row-indicator";
import { BotRowMenu } from "~/features/bots/bot-row-menu";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { cn } from "~/lib/utils";

function nameClassName(isActive: boolean, unread: boolean): string {
  if (unread) return "font-semibold text-foreground";
  if (isActive) return "text-sidebar-foreground";
  return "text-sidebar-muted-foreground group-hover/bot-row:text-sidebar-foreground";
}

export function BotRow({
  bot,
  isActive,
  unread,
}: {
  bot: Bot;
  isActive: boolean;
  unread: boolean;
}) {
  return (
    <ContextMenu.Root>
      <ContextMenu.Trigger render={<li className="group/bot-row relative list-none" />}>
        <Link
          to="/bots/$botId"
          params={{ botId: bot.id }}
          aria-current={isActive ? "page" : undefined}
          className={sidebarRowSurfaceClassName(isActive, false)}
        >
          <div className="flex h-9 min-w-0 items-center gap-2.5 px-(--sidebar-row-content-inset)">
            <BotAvatar bot={bot} className="size-6" />
            <span
              className={cn("min-w-0 flex-1 truncate text-sm", nameClassName(isActive, unread))}
              dir="auto"
            >
              {bot.name}
            </span>
            <span className="flex shrink-0 items-center transition-opacity group-hover/bot-row:opacity-0 pointer-coarse:opacity-0">
              <BotRowIndicator running={bot.running} unread={unread} />
            </span>
          </div>
        </Link>
        <BotRowMenu bot={bot} />
      </ContextMenu.Trigger>
      <ContextMenuPopup>
        <BotMenuItems bot={bot} />
      </ContextMenuPopup>
    </ContextMenu.Root>
  );
}
