import { AddConnectionDialog } from "~/features/connections/add-connection-dialog";
import { ConnectionDetailsPage } from "~/features/connections/connection-details";
import { ConnectionList } from "~/features/connections/connection-list";
import { useSettingsStore } from "~/state/settings-store";

export function ConnectionsPage() {
  const connectionId = useSettingsStore((state) => state.connectionId);
  return (
    <>
      {connectionId === null ? (
        <ConnectionList />
      ) : (
        <ConnectionDetailsPage key={connectionId} connectionId={connectionId} />
      )}
      <AddConnectionDialog />
    </>
  );
}
