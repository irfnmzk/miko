import { Menu } from "@base-ui/react/menu";
import { ChevronDownIcon } from "lucide-react";

import type { DiffScope } from "~/api/types";
import { DiffBranch, DiffUncommitted } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuRadioItem } from "~/components/ui/menu-radio-item";
import { diffScopeLabel } from "~/features/diff/diff-scope";

function isDiffScope(value: unknown): value is DiffScope {
  return value === DiffBranch || value === DiffUncommitted;
}

export function DiffScopeMenu({
  scope,
  onSelect,
}: {
  scope: DiffScope;
  onSelect: (scope: DiffScope) => void;
}) {
  const label = diffScopeLabel(scope);
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="xs" variant="secondary" />}
        className="max-w-full"
        aria-label={`Diff scope: ${label}`}
      >
        <span className="truncate" dir="auto">
          {label}
        </span>
        <ChevronDownIcon className="size-3.5 shrink-0 opacity-70" />
      </Menu.Trigger>
      <MenuPopup align="start">
        <Menu.RadioGroup
          value={scope}
          onValueChange={(value: unknown) => {
            if (isDiffScope(value)) onSelect(value);
          }}
        >
          <MenuRadioItem value={DiffBranch} closeOnClick>
            <span>{diffScopeLabel(DiffBranch)}</span>
          </MenuRadioItem>
          <MenuRadioItem value={DiffUncommitted} closeOnClick>
            <span>{diffScopeLabel(DiffUncommitted)}</span>
          </MenuRadioItem>
        </Menu.RadioGroup>
      </MenuPopup>
    </Menu.Root>
  );
}
