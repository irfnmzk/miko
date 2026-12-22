import type { AboutResponse } from "~/api/types";
import { type AvailableUpdate, type DeviceState, isServerMode } from "~/state/device-store";

export type AboutLine =
  | { kind: "detail"; label: string; value: string }
  | { kind: "update"; update: AvailableUpdate };

const loading = "…";
const unknownVersion = "unknown";

export function aboutLines(about: AboutResponse | null, device: DeviceState | null): AboutLine[] {
  const workspaceVersion = about?.version ?? loading;
  const updateLines: AboutLine[] = device?.update
    ? [{ kind: "update", update: device.update }]
    : [];
  const commitLines: AboutLine[] = about?.revision
    ? [{ kind: "detail", label: "Commit", value: about.revision.slice(0, 12) }]
    : [];
  if (!isServerMode(device)) {
    return [
      { kind: "detail", label: "Version", value: workspaceVersion },
      ...updateLines,
      ...commitLines,
    ];
  }
  return [
    { kind: "detail", label: "Desktop app", value: device?.appVersion ?? unknownVersion },
    ...updateLines,
    { kind: "detail", label: "Workspace", value: workspaceVersion },
    ...commitLines,
  ];
}
