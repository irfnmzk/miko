import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon, RefreshCwIcon, Trash2Icon } from "lucide-react";

import type { ModelEndpoint } from "~/api/types";
import { ModelLogo } from "~/components/icons/model-logo";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { endpointLine } from "~/features/harnesses/miko/endpoint-text";

export function EndpointRow({
  endpoint,
  busy,
  onRefresh,
  onRemove,
}: {
  endpoint: ModelEndpoint;
  busy: boolean;
  onRefresh: () => void;
  onRemove: () => void;
}) {
  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <ModelLogo logo={endpoint.logo} name={endpoint.name} className="size-6" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{endpoint.name}</span>
        <span
          className={
            endpoint.problem
              ? "truncate text-xs text-warning-foreground"
              : "truncate text-xs text-muted-foreground"
          }
        >
          {endpointLine(endpoint)}
        </span>
      </span>
      <Menu.Root>
        <Menu.Trigger
          disabled={busy}
          render={<Button size="icon-xs" variant="ghost-muted" />}
          aria-label={`More actions for ${endpoint.name}`}
        >
          <EllipsisIcon />
        </Menu.Trigger>
        <MenuPopup align="end">
          <MenuItem onClick={onRefresh}>
            <RefreshCwIcon />
            Refresh models
          </MenuItem>
          <MenuSeparator />
          <MenuItem variant="destructive" onClick={onRemove}>
            <Trash2Icon />
            Remove endpoint
          </MenuItem>
        </MenuPopup>
      </Menu.Root>
    </li>
  );
}
