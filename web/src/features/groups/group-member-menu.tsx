import { Menu } from "@base-ui/react/menu";
import { useNavigate } from "@tanstack/react-router";
import { EllipsisIcon, MessageCircleIcon, UserMinusIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function GroupMemberMenu({
  bot,
  canOpenChat,
  canRemove,
  onRemove,
}: {
  bot: Bot;
  canOpenChat: boolean;
  canRemove: boolean;
  onRemove: () => void;
}) {
  const navigate = useNavigate();
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${bot.name}`}
        className="shrink-0"
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        {canOpenChat ? (
          <MenuItem
            onClick={() => void navigate({ to: "/bots/$botId", params: { botId: bot.id } })}
          >
            <MessageCircleIcon />
            Open chat
          </MenuItem>
        ) : null}
        {canRemove ? (
          <MenuItem variant="destructive" onClick={onRemove}>
            <UserMinusIcon />
            Remove from group
          </MenuItem>
        ) : null}
      </MenuPopup>
    </Menu.Root>
  );
}
