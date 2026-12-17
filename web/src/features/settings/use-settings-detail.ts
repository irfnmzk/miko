import { useConnectionsStore } from "~/state/connections-store";
import { useHarnessesStore } from "~/state/harnesses-store";
import { useSettingsStore } from "~/state/settings-store";

export function useSettingsDetail(): { title: string } | undefined {
  const connectionId = useSettingsStore((state) => state.connectionId);
  const harnessId = useSettingsStore((state) => state.harnessId);
  const connection = useConnectionsStore((state) =>
    state.connections.find((each) => each.id === connectionId),
  );
  const harness = useHarnessesStore((state) =>
    state.catalogs.find((each) => each.id === harnessId),
  );
  if (connection) return connection;
  if (harnessId === null) return undefined;
  return { title: harness?.name ?? harnessId };
}
