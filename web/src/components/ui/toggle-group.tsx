import { ToggleGroup as ToggleGroupPrimitive } from "@base-ui/react/toggle-group";

import { ToggleGroupContext, type ToggleGroupStyle } from "~/components/ui/toggle-group-context";
import { cn } from "~/lib/utils";

const variantClassNames = {
  segmented: "gap-0.5 rounded-lg bg-input/40 p-0.5",
  default: "gap-0.5",
};

const attachedHorizontalClassName =
  "*:not-first:not-data-[slot=separator]:before:-start-[0.5px] *:not-last:not-data-[slot=separator]:before:-end-[0.5px] *:not-first:rounded-s-none *:not-last:rounded-e-none *:not-first:border-s-0 *:not-last:border-e-0 *:not-first:before:rounded-s-none *:not-last:before:rounded-e-none";

const attachedVerticalClassName =
  "*:not-first:not-data-[slot=separator]:before:-top-[0.5px] *:not-last:not-data-[slot=separator]:before:-bottom-[0.5px] flex-col *:not-first:rounded-t-none *:not-last:rounded-b-none *:not-first:border-t-0 *:not-last:border-b-0 *:not-first:before:rounded-t-none *:not-last:before:rounded-b-none *:data-[slot=toggle]:not-last:before:hidden dark:*:last:before:hidden dark:*:first:before:block";

function layoutClassName(variant: ToggleGroupStyle["variant"], horizontal: boolean): string {
  if (variant === "segmented" || variant === "default") return variantClassNames[variant];
  if (variant === null || variant === undefined) return variantClassNames.default;
  return horizontal ? attachedHorizontalClassName : attachedVerticalClassName;
}

function ToggleGroup({
  className,
  variant = "segmented",
  size: sizeProp,
  orientation = "horizontal",
  children,
  ...props
}: ToggleGroupPrimitive.Props & ToggleGroupStyle) {
  const size =
    sizeProp === undefined ? (variant === "segmented" ? "segmented" : "default") : sizeProp;
  const horizontal = orientation === "horizontal";
  return (
    <ToggleGroupPrimitive
      className={cn(
        "flex w-fit *:focus-visible:z-10 dark:*:[[data-slot=separator]:has(+[data-slot=toggle]:hover)]:before:bg-input/64 dark:*:[[data-slot=separator]:has(+[data-slot=toggle][data-pressed])]:before:bg-input dark:*:[[data-slot=toggle]:hover+[data-slot=separator]]:before:bg-input/64 dark:*:[[data-slot=toggle][data-pressed]+[data-slot=separator]]:before:bg-input",
        horizontal ? "*:pointer-coarse:after:min-w-auto" : "*:pointer-coarse:after:min-h-auto",
        layoutClassName(variant, horizontal),
        className,
      )}
      data-size={size}
      data-slot="toggle-group"
      data-variant={variant}
      orientation={orientation}
      {...props}
    >
      <ToggleGroupContext value={{ size, variant }}>{children}</ToggleGroupContext>
    </ToggleGroupPrimitive>
  );
}

export { ToggleGroup };
