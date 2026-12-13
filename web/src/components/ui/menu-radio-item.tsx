import { Menu as MenuPrimitive } from "@base-ui/react/menu";

import { cn } from "~/lib/utils";

const forcedColorsHighlightClassName =
  "forced-colors:data-highlighted:bg-[Highlight]! forced-colors:data-highlighted:text-[HighlightText]! forced-colors:data-highlighted:forced-color-adjust-none forced-colors:data-highlighted:[&_*]:text-[HighlightText]! forced-colors:data-highlighted:[&_[data-slot=kbd]]:bg-transparent!";

function MenuRadioItem({ className, children, ...props }: MenuPrimitive.RadioItem.Props) {
  return (
    <MenuPrimitive.RadioItem
      className={cn(
        "[&_svg]:-mx-0.5 flex min-h-8 in-data-[side=none]:min-w-[calc(var(--anchor-width)+1.25rem)] cursor-pointer items-center rounded-sm px-2 py-1 text-base text-foreground outline-none data-checked:bg-foreground/[0.08] data-disabled:pointer-events-none data-disabled:cursor-not-allowed data-highlighted:bg-accent data-highlighted:text-accent-foreground data-disabled:opacity-64 sm:min-h-7 sm:text-sm [&_svg:not([class*='size-'])]:size-4.5 sm:[&_svg:not([class*='size-'])]:size-4 [&_svg]:pointer-events-none [&_svg]:shrink-0",
        className,
        forcedColorsHighlightClassName,
      )}
      data-slot="menu-radio-item"
      {...props}
    >
      <span className="min-w-0 flex-1">{children}</span>
    </MenuPrimitive.RadioItem>
  );
}

export { MenuRadioItem };
