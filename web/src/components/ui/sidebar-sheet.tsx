import { Dialog as SheetPrimitive } from "@base-ui/react/dialog";
import type * as React from "react";

export function SidebarSheet({
  open,
  onOpenChange,
  children,
  ...props
}: React.ComponentProps<"div"> & { open: boolean; onOpenChange: (open: boolean) => void }) {
  return (
    <SheetPrimitive.Root open={open} onOpenChange={onOpenChange}>
      <SheetPrimitive.Portal keepMounted>
        <SheetPrimitive.Backdrop
          className="fixed inset-0 z-(--z-sheet) bg-background/60 backdrop-blur-xs transition-all duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0"
          data-slot="sheet-backdrop"
        />
        <SheetPrimitive.Viewport
          className="fixed inset-0 z-(--z-sheet) flex justify-start"
          data-slot="sheet-viewport"
        >
          <SheetPrimitive.Popup
            className="relative flex h-full w-[calc(100vw-0.75rem)] max-w-none flex-col border-e bg-sidebar text-sidebar-foreground shadow-lg/5 surface-grain transition-[opacity,translate] duration-200 ease-in-out will-change-transform data-ending-style:-translate-x-8 data-ending-style:opacity-0 data-starting-style:-translate-x-8 data-starting-style:opacity-0"
            data-mobile="true"
            data-slot="sidebar"
            style={{
              "--workspace-titlebar-content-left":
                "calc(var(--workspace-controls-left) + var(--workspace-titlebar-control-size) + var(--workspace-titlebar-control-gap))",
            }}
          >
            <SheetPrimitive.Title className="sr-only">Sidebar</SheetPrimitive.Title>
            <div
              className="flex h-full w-full flex-col pt-safe pb-safe pl-safe"
              data-sidebar="sidebar"
              {...props}
            >
              {children}
            </div>
          </SheetPrimitive.Popup>
        </SheetPrimitive.Viewport>
      </SheetPrimitive.Portal>
    </SheetPrimitive.Root>
  );
}
