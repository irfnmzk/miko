import {
  isDesktopWindow,
  sendTargetedWindowAction,
  sendWindowAction,
} from "~/features/desktop/desktop-bridge";
import {
  currentTarget,
  switcherRows,
  workspaceTitle,
} from "~/features/sidebar/workspace-switcher-rows";
import { useDeviceStore } from "~/state/device-store";
import { useMeStore } from "~/state/me-store";

export function useWorkspaceSwitcher() {
  const workspaceName = useMeStore((state) => state.me?.workspaceName);
  const device = useDeviceStore((state) => state.device);
  const current = currentTarget(device);

  return {
    title: workspaceTitle(workspaceName),
    switchable: isDesktopWindow(),
    rows: switcherRows(device),
    servers: device?.servers ?? [],
    current,
    switchTo: (target: string) => {
      if (target !== current) sendTargetedWindowAction("switch", target);
    },
    forget: (origin: string) => sendTargetedWindowAction("forget", origin),
    addServer: () => sendWindowAction("add-server"),
  };
}
