import { Select as SelectPrimitive } from "@base-ui/react/select";

import { cn } from "~/lib/utils";

function SelectSeparator({ className, ...props }: SelectPrimitive.Separator.Props) {
  return (
    <SelectPrimitive.Separator
      className={cn("mx-2 my-1 h-px bg-border forced-colors:bg-[GrayText]", className)}
      data-slot="select-separator"
      {...props}
    />
  );
}

export { SelectSeparator };
