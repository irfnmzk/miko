import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, PlayIcon, Trash2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";

export function RoutineRowMenu({
  name,
  onRunNow,
  onDelete,
}: {
  name: string;
  onRunNow: () => void;
  onDelete: () => void;
}) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${name}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        <MenuItem onClick={onRunNow}>
          <PlayIcon />
          Run now
        </MenuItem>
        <MenuSeparator />
        <MenuItem variant="destructive" onClick={onDelete}>
          <Trash2Icon />
          Delete
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
