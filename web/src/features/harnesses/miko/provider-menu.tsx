import { Menu } from "@base-ui/react/menu";
import { ChevronDownIcon, GlobeIcon } from "lucide-react";

import type { ModelProvider } from "~/api/types";
import { ModelLogo } from "~/components/icons/model-logo";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { otherChoice } from "~/features/harnesses/miko/endpoint-presets";

export function ProviderMenu({
  providers,
  chosen,
  onChoose,
}: {
  providers: readonly ModelProvider[];
  chosen: ModelProvider | null;
  onChoose: (choice: string) => void;
}) {
  return (
    <label className="flex min-w-0 flex-col gap-1.5">
      <span className="text-label text-muted-foreground">Provider</span>
      <Menu.Root>
        <Menu.Trigger
          render={<Button type="button" variant="outline" className="w-full justify-between" />}
        >
          <span className="flex min-w-0 items-center gap-2">
            {chosen ? (
              <ModelLogo logo={chosen.logo} name={chosen.name} className="size-4" />
            ) : (
              <GlobeIcon />
            )}
            <span className="truncate">{chosen?.name ?? "Other endpoint"}</span>
          </span>
          <ChevronDownIcon />
        </Menu.Trigger>
        <MenuPopup align="start" className="max-h-80 overflow-y-auto">
          {providers.map((provider) => (
            <MenuItem key={provider.id} onClick={() => onChoose(provider.id)}>
              <ModelLogo logo={provider.logo} name={provider.name} className="size-4" />
              {provider.name}
            </MenuItem>
          ))}
          <MenuSeparator />
          <MenuItem onClick={() => onChoose(otherChoice)}>
            <GlobeIcon />
            Other endpoint
          </MenuItem>
        </MenuPopup>
      </Menu.Root>
    </label>
  );
}
