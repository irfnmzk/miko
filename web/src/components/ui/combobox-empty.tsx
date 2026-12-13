import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";

import { cn } from "~/lib/utils";

function ComboboxEmpty({ className, ...props }: ComboboxPrimitive.Empty.Props) {
  return (
    <ComboboxPrimitive.Empty
      className={cn(
        "not-empty:p-2 text-center text-base text-muted-foreground sm:text-sm",
        className,
      )}
      data-slot="combobox-empty"
      {...props}
    />
  );
}

export { ComboboxEmpty };
