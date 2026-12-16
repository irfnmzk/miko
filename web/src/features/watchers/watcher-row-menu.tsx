import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, Trash2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function WatcherRowMenu({ name, onDelete }: { name: string; onDelete: () => void }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${name}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        <MenuItem variant="destructive" onClick={onDelete}>
          <Trash2Icon />
          Delete
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
