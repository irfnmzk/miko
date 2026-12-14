import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function CardButton({
  primary = false,
  disabled,
  onClick,
  children,
}: {
  primary?: boolean;
  disabled: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onClick}
      className={cn(
        "inline-flex h-9 min-w-16 cursor-pointer items-center justify-center rounded-full px-4 text-sm font-medium outline-none transition-[background-color,scale] active:scale-[0.97] focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
        primary
          ? "bg-foreground text-background hover:bg-foreground/90"
          : "text-muted-foreground hover:bg-muted hover:text-foreground",
      )}
    >
      {children}
    </button>
  );
}
