import { Switch } from "~/components/ui/switch";
import { thisDeviceNote } from "~/features/computers/computer-text";
import { useThisDevice } from "~/features/computers/use-this-device";
import { SettingsGroup } from "~/features/settings/settings-section";

export function ThisDeviceRow() {
  const device = useThisDevice();
  if (!device.shown) return null;

  return (
    <SettingsGroup label="This device">
      <li className="flex flex-col gap-1.5 px-4 py-3">
        <div className="flex min-w-0 items-center gap-3">
          <span className="flex min-w-0 flex-1 flex-col">
            <span className="truncate text-sm font-medium text-foreground">
              Use this device as a computer
            </span>
            <span className="text-xs text-muted-foreground">
              {thisDeviceNote(device.name, device.on, device.connected)}
            </span>
          </span>
          <Switch
            checked={device.on}
            disabled={device.busy}
            aria-label="Use this device as a computer"
            onCheckedChange={device.change}
          />
        </div>
        {device.error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {device.error}
          </p>
        ) : null}
      </li>
    </SettingsGroup>
  );
}
