import { SidebarTrigger } from "~/components/ui/sidebar-trigger";
import { useMobileBackBotId } from "~/features/sidebar/use-mobile-back";

export function SidebarControl() {
  const backBotId = useMobileBackBotId();
  return (
    <div
      className="pointer-events-none fixed left-[var(--workspace-controls-left)] group-data-[sidebar-state=expanded]/sidebar-wrapper:left-[calc(var(--sidebar-width)-var(--workspace-titlebar-control-size)-0.5rem)] top-[var(--workspace-controls-top)] z-50 flex h-[var(--workspace-topbar-height)] items-center"
      data-sidebar-control=""
    >
      <SidebarTrigger
        className="pointer-events-auto"
        aria-label="Toggle main sidebar"
        backBotId={backBotId}
      />
    </div>
  );
}
