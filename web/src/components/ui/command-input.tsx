import { SearchIcon } from "lucide-react";
import type * as React from "react";

import { cn } from "~/lib/utils";

function CommandInput({
  className,
  inputClassName,
  ...props
}: React.ComponentProps<"input"> & { inputClassName?: string }) {
  return (
    <div className={cn("px-[var(--command-shell-inset)] py-1.5", className)}>
      <div className="relative w-full text-foreground has-disabled:opacity-64">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-y-0 start-px z-10 flex items-center ps-[calc(var(--command-shell-inset)+0.0625rem)] opacity-80 [&_svg]:-mx-0.5"
          data-slot="autocomplete-start-addon"
        >
          <SearchIcon className="size-4.5 translate-x-0.5 text-icon-muted sm:size-4" />
        </div>
        <span
          className="relative inline-flex w-full rounded-lg border border-transparent bg-transparent text-base text-foreground ring-ring/24 transition-shadow sm:text-sm"
          data-size="lg"
          data-slot="input-control"
        >
          <input
            autoFocus
            spellCheck={false}
            autoComplete="off"
            className={cn(
              "h-9.5 w-full min-w-0 rounded-[inherit] ps-9 pe-[calc(--spacing(3)-1px)] leading-9.5 outline-none placeholder:text-placeholder sm:h-8.5 sm:ps-[calc(var(--command-shell-inset)+1.5rem)] sm:leading-8.5 [transition:background-color_5000000s_ease-in-out_0s]",
              inputClassName,
            )}
            data-slot="autocomplete-input"
            {...props}
          />
        </span>
      </div>
    </div>
  );
}

export { CommandInput };
