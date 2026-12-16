import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, ImageMinusIcon, Trash2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function MachineRowMenu({
  name,
  busy,
  onCleanImages,
  onRemove,
}: {
  name: string;
  busy: boolean;
  onCleanImages: () => void;
  onRemove: (() => void) | null;
}) {
  return (
    <Menu.Root>
      <Menu.Trigger
        disabled={busy}
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${name}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        <MenuItem onClick={onCleanImages}>
          <ImageMinusIcon />
          Remove old images
        </MenuItem>
        {onRemove ? (
          <MenuItem variant="destructive" onClick={onRemove}>
            <Trash2Icon />
            Remove machine
          </MenuItem>
        ) : null}
      </MenuPopup>
    </Menu.Root>
  );
}
