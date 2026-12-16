import { useState } from "react";

import { addDevice, describeError, removeComputer } from "~/api/client";
import { canTurnOnThisDevice } from "~/features/computers/computer-text";
import { encodeDeviceLink, sendWindowAction } from "~/features/desktop/desktop-bridge";
import { useComputersStore } from "~/state/computers-store";
import { isServerMode, useDeviceStore } from "~/state/device-store";
import { refreshComputers } from "~/state/sync";

export function useThisDevice() {
  const device = useDeviceStore((store) => store.device);
  const computers = useComputersStore((store) => store.computers);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const shown = isServerMode(device);
  const on = device !== null && computers.some((computer) => computer.id === device.computerId);

  async function turnOn() {
    if (device === null) return;
    const created = await addDevice({ name: device.name, hostKey: device.hostKey });
    sendWindowAction(
      "device-on",
      encodeDeviceLink({
        computerId: created.computer.id,
        token: created.token,
        serverKey: created.serverKey,
      }),
    );
  }

  async function turnOff() {
    if (device === null) return;
    await removeComputer(device.computerId);
    sendWindowAction("device-off");
  }

  async function change(wanted: boolean) {
    setBusy(true);
    setError(null);
    try {
      await (wanted ? turnOn() : turnOff());
      await refreshComputers();
    } catch (caught) {
      setError(describeError(caught, "miko could not change this device."));
    } finally {
      setBusy(false);
    }
  }

  const status = {
    name: device?.name ?? "",
    on,
    connected: device?.connected ?? false,
    runtimeChecked: device?.runtimeChecked ?? false,
    runtimeProblem: device?.runtimeProblem ?? "",
  };

  return {
    shown,
    on,
    status,
    canChange: on || canTurnOnThisDevice(status),
    busy,
    error,
    change: (wanted: boolean) => void change(wanted),
  };
}
