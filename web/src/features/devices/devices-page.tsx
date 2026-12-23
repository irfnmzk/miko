import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { DeviceRow } from "~/features/devices/device-row";
import { PairingBox } from "~/features/devices/pairing-box";
import { canPairPhone } from "~/features/devices/phone-sharing-text";
import { PhoneSharingRow } from "~/features/devices/phone-sharing-row";
import { useDevices } from "~/features/devices/use-devices";
import { usePhoneSharing } from "~/features/devices/use-phone-sharing";
import { NotificationsRow } from "~/features/notifications/notifications-row";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { useHosting } from "~/state/me-store";

export function DevicesPage() {
  const devices = useDevices();
  const phoneOnly = useHosting().phoneSharing;
  const phone = usePhoneSharing(phoneOnly);
  const pairDisabled = devices.busy || (phoneOnly && !canPairPhone(phone.sharing));

  return (
    <SettingsSection
      title="Devices"
      action={
        <Button size="sm" variant="outline" disabled={pairDisabled} onClick={devices.pairAnother}>
          <PlusIcon />
          {phoneOnly ? "Pair a phone" : "Pair a device"}
        </Button>
      }
    >
      {devices.pairing && phoneOnly && phone.sharing ? (
        <PairingBox
          pairing={devices.pairing}
          appServer={phone.sharing.address}
          message="Scan this with the miko app on your phone."
          onClose={devices.closePairing}
        />
      ) : null}
      {devices.pairing && !phoneOnly ? (
        <PairingBox pairing={devices.pairing} onClose={devices.closePairing} />
      ) : null}
      {phoneOnly ? (
        <SettingsGroup label="Phone">
          <PhoneSharingRow
            sharing={phone.sharing}
            busy={phone.busy}
            error={phone.error}
            onCheck={() => void phone.check()}
            onTurn={(on) => void phone.turn(on)}
            onChoose={(network) => void phone.choose(network)}
          />
        </SettingsGroup>
      ) : (
        <SettingsGroup label="Notifications">
          <NotificationsRow />
        </SettingsGroup>
      )}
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
