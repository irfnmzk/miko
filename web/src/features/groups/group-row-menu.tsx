import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon } from "lucide-react";

import type { Group } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuPopup } from "~/components/ui/menu-popup";
import { GroupMenuItems } from "~/features/groups/group-menu-items";

export function GroupRowMenu({ group }: { group: Group }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${group.name}`}
        className="absolute top-1/2 right-1.5 z-20 -translate-y-1/2 opacity-0 transition-opacity group-hover/group-row:opacity-100 focus-visible:opacity-100 data-popup-open:opacity-100 pointer-coarse:opacity-100 max-md:hidden"
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="start">
        <GroupMenuItems group={group} />
      </MenuPopup>
    </Menu.Root>
  );
}
