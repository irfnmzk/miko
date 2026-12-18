import type { DeviceState } from "~/state/device-store";
import { switcherRows } from "~/features/sidebar/workspace-switcher-rows";
import type { SwitcherRow } from "~/features/sidebar/workspace-switcher-rows";

export const retryEveryMilliseconds = 10_000;

export function otherWorkspaces(device: DeviceState | null, unreachable: string): SwitcherRow[] {
  return switcherRows(device).filter((row) => row.target !== unreachable);
}
