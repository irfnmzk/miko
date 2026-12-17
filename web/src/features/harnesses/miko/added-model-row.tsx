import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, Trash2Icon } from "lucide-react";

import type { EndpointModel } from "~/api/types";
import { ModelLogo } from "~/components/icons/model-logo";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { modelDetailLine } from "~/features/harnesses/miko/model-filter";

export function AddedModelRow({
  model,
  busy,
  onRemove,
}: {
  model: EndpointModel;
  busy: boolean;
  onRemove: () => void;
}) {
  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-2.5">
      <ModelLogo logo={model.logo} name={model.vendor || model.name} />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm text-foreground">{model.name}</span>
        <span className="truncate text-xs text-muted-foreground">{modelDetailLine(model)}</span>
      </span>
      <Menu.Root>
        <Menu.Trigger
          disabled={busy}
          render={<Button size="icon-xs" variant="ghost-muted" />}
          aria-label={`More actions for ${model.name}`}
        >
          <EllipsisIcon />
        </Menu.Trigger>
        <MenuPopup align="end">
          <MenuItem variant="destructive" onClick={onRemove}>
            <Trash2Icon />
            Remove
          </MenuItem>
        </MenuPopup>
      </Menu.Root>
    </li>
  );
}
