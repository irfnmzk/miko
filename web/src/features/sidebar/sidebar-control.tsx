import { SidebarTrigger } from "~/components/ui/sidebar-trigger";

export function SidebarControl() {
  return (
    <div
      className="pointer-events-none fixed left-[var(--workspace-controls-left)] top-[var(--workspace-controls-top)] z-50 flex h-[var(--workspace-topbar-height)] items-center"
      data-sidebar-control=""
    >
      <SidebarTrigger className="pointer-events-auto" aria-label="Toggle main sidebar" />
    </div>
  );
}
