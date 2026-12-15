import { ContextMenu } from "@base-ui/react/context-menu";
import { Link } from "@tanstack/react-router";

import type { Bot, Group } from "~/api/types";
import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { BotRowIndicator } from "~/features/bots/bot-row-indicator";
import { GroupAvatars } from "~/features/groups/group-avatars";
import { groupRowAvatarClasses } from "~/features/groups/group-row-avatar-classes";
import { GroupMenuItems } from "~/features/groups/group-menu-items";
import { GroupRowMenu } from "~/features/groups/group-row-menu";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { chatTime } from "~/lib/chat-time";
import { cn } from "~/lib/utils";

export function GroupRow({
  group,
  members,
  preview,
  isActive,
  busy,
}: {
  group: Group;
  members: Bot[];
  preview: string;
  isActive: boolean;
  busy: boolean;
}) {
  const avatarClasses = groupRowAvatarClasses(members.length, preview === "");
  return (
    <ContextMenu.Root>
      <ContextMenu.Trigger render={<li className="group/group-row relative list-none" />}>
        <Link
          to="/groups/$groupId"
          params={{ groupId: group.id }}
          aria-current={isActive ? "page" : undefined}
          className={sidebarRowSurfaceClassName(isActive, false)}
        >
          <div
            className={cn(
              "flex min-w-0 items-center gap-2.5 px-(--sidebar-row-content-inset)",
              preview === "" ? "h-9" : "h-13",
              "max-md:h-18 max-md:gap-3",
              "md:group-hover/group-row:pe-8 md:group-has-[[data-popup-open]]/group-row:pe-8 md:pointer-coarse:pe-8",
            )}
          >
            <GroupAvatars
              members={members}
              className={avatarClasses.className}
              avatarClassName={avatarClasses.avatarClassName}
            />
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="flex min-w-0 items-center gap-1.5">
                <span
                  className={cn(
                    "min-w-0 truncate text-sm max-md:text-base",
                    isActive
                      ? "text-sidebar-foreground"
                      : "text-sidebar-muted-foreground group-hover/group-row:text-sidebar-foreground",
                  )}
                  dir="auto"
                >
                  {group.name}
                </span>
                <span className="ms-auto shrink-0 text-xs text-sidebar-muted-foreground md:hidden">
                  {chatTime(group.lastMessageAt)}
                </span>
              </span>
              {preview === "" ? null : (
                <span
                  className="truncate text-xs text-sidebar-muted-foreground max-md:text-sm"
                  dir="auto"
                >
                  {preview}
                </span>
              )}
            </span>
            <span className="flex shrink-0 items-center md:group-hover/group-row:hidden md:group-has-[[data-popup-open]]/group-row:hidden md:pointer-coarse:hidden">
              <BotRowIndicator running={busy} unread={false} needsYou={group.needsYou} />
            </span>
          </div>
        </Link>
        <GroupRowMenu group={group} />
      </ContextMenu.Trigger>
      <ContextMenuPopup>
        <GroupMenuItems group={group} />
      </ContextMenuPopup>
    </ContextMenu.Root>
  );
}
