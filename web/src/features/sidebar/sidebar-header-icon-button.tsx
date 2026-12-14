import type { ReactNode } from "react";

import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { cn } from "~/lib/utils";

export function SidebarHeaderIconButton({
  label,
  disabled,
  onClick,
  className,
  children,
}: {
  label: string;
  disabled?: boolean;
  className?: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <SidebarMenuButton
      size="icon"
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={cn("relative size-7 shrink-0 not-pointer-fine:overflow-visible", className)}
    >
      {children}
      <span
        aria-hidden
        className="absolute left-1/2 top-1/2 -z-10 size-[max(100%,3rem)] -translate-1/2 pointer-fine:hidden"
      />
    </SidebarMenuButton>
  );
}
