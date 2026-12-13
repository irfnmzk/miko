import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";
import { SearchIcon } from "lucide-react";

import { cn } from "~/lib/utils";

function ComboboxSearchInput({ className, ...props }: ComboboxPrimitive.Input.Props) {
  return (
    <label className="block min-w-0 shrink-0 cursor-text px-3 pt-2.5">
      <div className="relative -translate-y-px border-b border-border/70 pb-1.5 transition-colors focus-within:border-ring">
        <SearchIcon
          aria-hidden="true"
          className="pointer-events-none absolute top-1.5 left-0 size-4 shrink-0 text-muted-foreground/55"
        />
        <ComboboxPrimitive.Input
          aria-label={props.placeholder}
          className={cn(
            "flex h-6.5 w-full min-w-0 rounded-none bg-transparent ps-5 pe-[calc(--spacing(2.5)-1px)] font-sans text-sm leading-6.5 outline-none placeholder:text-placeholder [transition:background-color_5000000s_ease-in-out_0s]",
            className,
          )}
          data-slot="combobox-input"
          {...props}
        />
      </div>
    </label>
  );
}

export { ComboboxSearchInput };
