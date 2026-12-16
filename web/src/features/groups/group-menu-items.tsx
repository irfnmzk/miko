import { LogOutIcon, PencilIcon, PinIcon, PinOffIcon, Trash2Icon } from "lucide-react";

import type { Group } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { togglePinnedEntry } from "~/features/chats/chat-actions";
import { MoveToSectionMenu } from "~/features/chats/move-to-section-menu";
import { isGroupMaker } from "~/features/groups/group-permissions";
import {
  openDeleteGroupDialog,
  openLeaveGroupDialog,
  openRenameGroupDialog,
} from "~/state/group-dialogs-store";
import { useMyId } from "~/state/me-store";

export function GroupMenuItems({ group }: { group: Group }) {
  const entry = { kind: "group", group } as const;
  const maker = isGroupMaker(group, useMyId());
  return (
    <>
      <MenuItem onClick={() => togglePinnedEntry(entry)}>
        {group.pinned ? <PinOffIcon /> : <PinIcon />}
        {group.pinned ? "Unpin" : "Pin"}
      </MenuItem>
      <MoveToSectionMenu entry={entry} />
      <MenuSeparator />
      <MenuItem onClick={() => openRenameGroupDialog(group)}>
        <PencilIcon />
        Rename
      </MenuItem>
      <MenuSeparator />
      {maker ? (
        <MenuItem variant="destructive" onClick={() => openDeleteGroupDialog(group)}>
          <Trash2Icon />
          Delete
        </MenuItem>
      ) : (
        <MenuItem variant="destructive" onClick={() => openLeaveGroupDialog(group)}>
          <LogOutIcon />
          Leave group
        </MenuItem>
      )}
    </>
  );
}
