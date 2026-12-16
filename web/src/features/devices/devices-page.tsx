import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { DeviceRow } from "~/features/devices/device-row";
import { PairingBox } from "~/features/devices/pairing-box";
import { ServerConnectionRow } from "~/features/devices/server-connection-row";
import { useDevices } from "~/features/devices/use-devices";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function DevicesPage() {
  const devices = useDevices();

  return (
    <SettingsSection
      title="Devices"
      action={
        <Button size="sm" variant="outline" disabled={devices.busy} onClick={devices.pairAnother}>
          <PlusIcon />
          Pair a device
        </Button>
      }
    >
      {devices.pairing ? (
        <PairingBox pairing={devices.pairing} onClose={devices.closePairing} />
      ) : null}
      <ServerConnectionRow />
      {devices.sessions === null ? <LoadingState label="Reading devices" /> : null}
      {devices.sessions === null ? null : (
        <SettingsGroup label="Signed-in devices">
          {devices.sessions.map((session) => (
            <DeviceRow
              key={session.id}
              session={session}
              readAt={devices.readAt}
              busy={devices.busy}
              onRevoke={() => void devices.revoke(session)}
            />
          ))}
        </SettingsGroup>
      )}
      {devices.error ? (
        <p role="alert" className="text-sm text-destructive-foreground">
          {devices.error}
        </p>
      ) : null}
    </SettingsSection>
  );
}
