import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";

import { ScrollArea } from "~/components/ui/scroll-area";
import { cn } from "~/lib/utils";

function ComboboxList({
  className,
  scrollAreaClassName,
  ...props
}: ComboboxPrimitive.List.Props & { scrollAreaClassName?: string }) {
  return (
    <ScrollArea className={scrollAreaClassName} scrollFade>
      <ComboboxPrimitive.List
        className={cn("not-empty:scroll-py-1 not-empty:px-1 not-empty:py-1", className)}
        data-slot="combobox-list"
        {...props}
      />
    </ScrollArea>
  );
}

export { ComboboxList };
