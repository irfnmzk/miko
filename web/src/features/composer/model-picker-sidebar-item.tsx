import { Toolbar } from "@base-ui/react/toolbar";
import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";

import type { HarnessCatalog } from "~/api/types";
import { ProviderIcon } from "~/components/icons/provider-icon";
import { TooltipPopup } from "~/components/ui/tooltip-popup";
import { cn } from "~/lib/utils";

const railButtonClassName =
  "relative isolate flex w-full cursor-pointer aspect-square items-center justify-center rounded-md transition-colors hover:bg-foreground/10 focus-visible:bg-foreground/10 focus-visible:outline-none";

function harnessTooltip(catalog: HarnessCatalog, locked: boolean): string {
  if (!catalog.available) {
    return catalog.problem
      ? `${catalog.name}: Unavailable. ${catalog.problem}`
      : `${catalog.name}: Unavailable.`;
  }
  if (locked) {
    return `${catalog.name} is unavailable in this session. Start a new session to switch harnesses.`;
  }
  return catalog.name;
}

export function ModelPickerSidebarItem({
  catalog,
  selected,
  locked,
  onSelect,
}: {
  catalog: HarnessCatalog;
  selected: boolean;
  locked: boolean;
  onSelect: (harnessId: string) => void;
}) {
  const disabled = !catalog.available || locked;
  const tooltip = harnessTooltip(catalog, locked);
  const button = (
    <Toolbar.Button
      className={cn(
        railButtonClassName,
        disabled && "cursor-not-allowed opacity-50 hover:bg-transparent",
      )}
      onClick={() => {
        if (!disabled) onSelect(catalog.id);
      }}
      disabled={disabled}
      focusableWhenDisabled
      aria-pressed={selected}
      type="button"
      aria-label={tooltip}
    >
      <ProviderIcon harnessId={catalog.id} className="z-30 size-6" iconClassName="size-5" />
    </Toolbar.Button>
  );

  return (
    <div className="relative w-full" data-model-picker-provider={catalog.id}>
      <TooltipPrimitive.Root>
        <TooltipPrimitive.Trigger
          render={disabled ? <span className="relative block w-full">{button}</span> : button}
        />
        <TooltipPopup side="left" sideOffset={8} align="center">
          {tooltip}
        </TooltipPopup>
      </TooltipPrimitive.Root>
    </div>
  );
}
