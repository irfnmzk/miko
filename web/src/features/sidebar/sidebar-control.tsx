import { SidebarTrigger } from "~/components/ui/sidebar-trigger";
import { useMobileBackBotId } from "~/features/sidebar/use-mobile-back";
import { isSetupShown, useSetupStore } from "~/state/setup-store";

export function SidebarControl() {
  const setupShown = useSetupStore((state) => isSetupShown(state.setup));
  const backBotId = useMobileBackBotId();
  if (setupShown) return null;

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
