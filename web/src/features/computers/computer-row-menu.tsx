import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, GaugeIcon, TerminalIcon, Trash2Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";

export function ComputerRowMenu({
  name,
  busy,
  onResize,
  onJoinAgain,
  onDelete,
}: {
  name: string;
  busy: boolean;
  onResize: (() => void) | null;
  onJoinAgain: (() => void) | null;
  onDelete: (() => void) | null;
}) {
  if (!onResize && !onJoinAgain && !onDelete) return null;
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
        {onResize ? (
          <MenuItem onClick={onResize}>
            <GaugeIcon />
            Resize
          </MenuItem>
        ) : null}
        {onJoinAgain ? (
          <MenuItem onClick={onJoinAgain}>
            <TerminalIcon />
            Join command
          </MenuItem>
        ) : null}
        {onDelete ? (
          <MenuItem variant="destructive" onClick={onDelete}>
            <Trash2Icon />
            Delete
          </MenuItem>
        ) : null}
      </MenuPopup>
    </Menu.Root>
  );
}
