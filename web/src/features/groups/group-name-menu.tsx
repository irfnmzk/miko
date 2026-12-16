import { Menu } from "@base-ui/react/menu";
import { ChevronDownIcon, LogOutIcon, PencilIcon, Trash2Icon } from "lucide-react";

import type { Bot, Group } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { GroupAvatars } from "~/features/groups/group-avatars";
import { isGroupMaker } from "~/features/groups/group-permissions";
import {
  openDeleteGroupDialog,
  openLeaveGroupDialog,
  openRenameGroupDialog,
} from "~/state/group-dialogs-store";
import { useMyId } from "~/state/me-store";

export function GroupNameMenu({ group, members }: { group: Group; members: Bot[] }) {
  const maker = isGroupMaker(group, useMyId());
  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label={`${group.name} menu`}
        className="pointer-events-auto flex max-w-full min-w-0 cursor-pointer items-center gap-2.5 rounded-lg py-1.5 pr-2 pl-1.5 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring data-popup-open:bg-accent"
      >
        <GroupAvatars members={members} avatarClassName="ring-background" />
        <h2 className="min-w-0 truncate text-base font-semibold text-foreground" dir="auto">
          {group.name}
        </h2>
        <ChevronDownIcon className="size-4 shrink-0 text-muted-foreground" />
      </Menu.Trigger>
      <MenuPopup align="center">
        <MenuItem onClick={() => openRenameGroupDialog(group)}>
          <PencilIcon />
          Rename
        </MenuItem>
        <MenuSeparator />
        {maker ? (
          <MenuItem variant="destructive" onClick={() => openDeleteGroupDialog(group)}>
            <Trash2Icon />
            Delete group
          </MenuItem>
        ) : (
          <MenuItem variant="destructive" onClick={() => openLeaveGroupDialog(group)}>
            <LogOutIcon />
            Leave group
          </MenuItem>
        )}
      </MenuPopup>
    </Menu.Root>
  );
}
