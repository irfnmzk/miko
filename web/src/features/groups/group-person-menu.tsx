import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, UserMinusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function GroupPersonMenu({ name, onRemove }: { name: string; onRemove: () => void }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${name}`}
        className="shrink-0"
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        <MenuItem variant="destructive" onClick={onRemove}>
          <UserMinusIcon />
          Remove from group
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
