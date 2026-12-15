import { ContextMenu } from "@base-ui/react/context-menu";
import { Link } from "@tanstack/react-router";

import type { Bot } from "~/api/types";
import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotMenuItems } from "~/features/bots/bot-menu-items";
import { BotRowIndicator } from "~/features/bots/bot-row-indicator";
import { BotRowMenu } from "~/features/bots/bot-row-menu";
import { replyPreview } from "~/features/bots/reply-preview";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { chatTime } from "~/lib/chat-time";
import { cn } from "~/lib/utils";

function nameClassName(isActive: boolean, unread: boolean): string {
  if (unread) return "font-semibold text-foreground";
  if (isActive) return "text-sidebar-foreground";
  return "text-sidebar-muted-foreground group-hover/bot-row:text-sidebar-foreground";
}

function previewClassName(unread: boolean): string {
  if (unread) return "text-sidebar-foreground";
  return "text-sidebar-muted-foreground";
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
  const preview = replyPreview(bot.lastReply);
  const time = chatTime(bot.lastReplyAt);
  return (
    <ContextMenu.Root>
      <ContextMenu.Trigger render={<li className="group/bot-row relative list-none" />}>
        <Link
          to="/bots/$botId"
          params={{ botId: bot.id }}
          aria-current={isActive ? "page" : undefined}
          className={sidebarRowSurfaceClassName(isActive, false)}
        >
          <div
            className={cn(
              "flex min-w-0 items-center gap-2.5 px-(--sidebar-row-content-inset)",
              preview === "" ? "h-9" : "h-13",
              "max-md:h-18 max-md:gap-3",
              "md:group-hover/bot-row:pe-8 md:group-has-[[data-popup-open]]/bot-row:pe-8 md:pointer-coarse:pe-8",
            )}
          >
            <BotAvatar
              bot={bot}
              className={cn(preview === "" ? "size-6" : "size-8", "max-md:size-12")}
            />
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="flex min-w-0 items-center gap-1.5">
                <span
                  className={cn(
                    "truncate text-sm max-md:text-base",
                    nameClassName(isActive, unread),
                  )}
                  dir="auto"
                >
                  {bot.name}
                </span>
                {bot.label.trim() === "" ? null : (
                  <span className="shrink-0 truncate text-xs text-sidebar-muted-foreground/75 max-w-24">
                    {bot.label}
                  </span>
                )}
                <span className="ms-auto shrink-0 text-xs text-sidebar-muted-foreground md:hidden">
                  {time}
                </span>
              </span>
              {preview === "" ? null : (
                <span
                  className={cn("truncate text-xs max-md:text-sm", previewClassName(unread))}
                  dir="auto"
                >
                  {preview}
                </span>
              )}
            </span>
            <span className="flex shrink-0 items-center md:group-hover/bot-row:hidden md:group-has-[[data-popup-open]]/bot-row:hidden md:pointer-coarse:hidden">
              <BotRowIndicator running={bot.running} unread={unread} needsYou={bot.needsYou} />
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
