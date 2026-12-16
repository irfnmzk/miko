import { sendTargetedWindowAction } from "~/features/desktop/desktop-bridge";
import { serverHost } from "~/features/sidebar/workspace-switcher-rows";
import { useDeviceStore } from "~/state/device-store";

export function useSavedServers() {
  const origins = useDeviceStore((state) => state.device?.servers);
  return {
    servers: (origins ?? []).map((origin) => ({ origin, host: serverHost(origin) })),
    open: (origin: string) => sendTargetedWindowAction("switch", origin),
  };
}
