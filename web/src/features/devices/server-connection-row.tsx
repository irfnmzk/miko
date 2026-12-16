import { UnplugIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";
import { SettingsGroup } from "~/features/settings/settings-section";
import { isServerMode, useDeviceStore } from "~/state/device-store";

export function ServerConnectionRow() {
  const device = useDeviceStore((store) => store.device);
  if (device === null || !isServerMode(device)) return null;

  return (
    <SettingsGroup label="This app">
      <li className="flex min-w-0 items-center gap-3 px-4 py-3">
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">This app's server</span>
          <span className="truncate text-xs text-muted-foreground">{device.server}</span>
        </span>
        <Button size="sm" variant="outline" onClick={() => sendWindowAction("leave-server")}>
          <UnplugIcon />
          Disconnect
        </Button>
      </li>
    </SettingsGroup>
  );
}
