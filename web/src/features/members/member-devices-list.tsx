import type { Member } from "~/api/types";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogTitle } from "~/components/ui/dialog-title";
import { LoadingState } from "~/components/ui/loading-state";
import { DeviceRow } from "~/features/devices/device-row";
import { possessive } from "~/features/members/member-names";
import { useMemberDevices } from "~/features/members/use-member-devices";
import { SettingsGroup } from "~/features/settings/settings-section";

export function MemberDevicesList({ member }: { member: Member }) {
  const list = useMemberDevices(member);

  return (
    <>
      <DialogHeader>
        <DialogTitle>{possessive(member.name)} devices</DialogTitle>
      </DialogHeader>
      <DialogPanel>
        {list.devices === null && list.error === "" ? (
          <LoadingState label="Reading devices" />
        ) : null}
        {list.devices !== null && list.devices.length === 0 ? (
          <p className="text-sm text-muted-foreground">No signed-in devices.</p>
        ) : null}
        {list.devices !== null && list.devices.length > 0 ? (
          <SettingsGroup label={`${possessive(member.name)} devices`}>
            {list.devices.map((device) => (
              <DeviceRow
                key={device.id}
                session={device}
                readAt={list.readAt}
                busy={list.busy}
                onRevoke={() => list.revoke(device)}
              />
            ))}
          </SettingsGroup>
        ) : null}
        {list.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {list.error}
          </p>
        ) : null}
      </DialogPanel>
    </>
  );
}
