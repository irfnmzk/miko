import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, GaugeIcon, LaptopIcon, LinkIcon, UserMinusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";

export function MemberRowMenu({
  name,
  busy,
  onSignInLink,
  onLimits,
  onDevices,
  onRemove,
}: {
  name: string;
  busy: boolean;
  onSignInLink: () => void;
  onLimits: (() => void) | null;
  onDevices: () => void;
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
        <MenuItem onClick={onSignInLink}>
          <LinkIcon />
          Sign-in link
        </MenuItem>
        {onLimits ? (
          <MenuItem onClick={onLimits}>
            <GaugeIcon />
            Limits…
          </MenuItem>
        ) : null}
        <MenuItem onClick={onDevices}>
          <LaptopIcon />
          Devices…
        </MenuItem>
        {onRemove ? (
          <>
            <MenuSeparator />
            <MenuItem variant="destructive" onClick={onRemove}>
              <UserMinusIcon />
              Remove member
            </MenuItem>
          </>
        ) : null}
      </MenuPopup>
    </Menu.Root>
  );
}
