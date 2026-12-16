import { Menu } from "@base-ui/react/menu";
import { ChevronDownIcon, PlusIcon, Trash2Icon } from "lucide-react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuRadioItem } from "~/components/ui/menu-radio-item";
import { MenuRadioItemIndicator } from "~/components/ui/menu-radio-item-indicator";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { MenuSubmenuTrigger } from "~/components/ui/menu-submenu-trigger";
import { serverHost } from "~/features/sidebar/workspace-switcher-rows";
import { useWorkspaceSwitcher } from "~/features/sidebar/use-workspace-switcher";

export function WorkspaceSwitcher({ className }: { className: string }) {
  const switcher = useWorkspaceSwitcher();

  return (
    <Menu.Root>
      <Menu.Trigger aria-label={`${switcher.title}, switch workspace`} className={className}>
        <span className="inline-flex min-w-0 items-center gap-1 text-sm font-medium tracking-tight">
          <MikoLogo className="mr-1 size-5 rounded-[5px]" />
          <span className="truncate [text-box:trim-both_cap_alphabetic] supports-[text-box:trim-both_cap_alphabetic]:py-1">
            {switcher.title}
          </span>
          <ChevronDownIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        </span>
      </Menu.Trigger>
      <MenuPopup align="start" className="max-w-72">
        <Menu.RadioGroup
          value={switcher.current}
          onValueChange={(value: unknown) => {
            if (typeof value === "string") switcher.switchTo(value);
          }}
        >
          {switcher.rows.map((row) => (
            <MenuRadioItem key={row.target} value={row.target} closeOnClick>
              <span className="flex min-w-0 items-center gap-2">
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate">{row.title}</span>
                  <span className="truncate text-xs text-muted-foreground">{row.subtitle}</span>
                </span>
                <MenuRadioItemIndicator />
              </span>
            </MenuRadioItem>
          ))}
        </Menu.RadioGroup>
        <MenuSeparator />
        <MenuItem onClick={switcher.addServer}>
          <PlusIcon />
          Connect to a server…
        </MenuItem>
        {switcher.servers.length > 0 ? (
          <Menu.SubmenuRoot>
            <MenuSubmenuTrigger>
              <Trash2Icon />
              Forget a server
            </MenuSubmenuTrigger>
            <MenuPopup side="inline-end" align="start" sideOffset={0}>
              {switcher.servers.map((origin) => (
                <MenuItem
                  key={origin}
                  variant="destructive"
                  onClick={() => switcher.forget(origin)}
                >
                  {serverHost(origin)}
                </MenuItem>
              ))}
            </MenuPopup>
          </Menu.SubmenuRoot>
        ) : null}
      </MenuPopup>
    </Menu.Root>
  );
}
