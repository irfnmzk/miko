import { PlugIcon, PlusIcon } from "lucide-react";

import type { Connection } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Empty } from "~/components/ui/empty";
import { EmptyMedia } from "~/components/ui/empty-media";
import { EmptyTitle } from "~/components/ui/empty-title";
import { ConnectionRow } from "~/features/connections/connection-row";
import { botNames } from "~/features/connections/connection-status";
import { useBotNames } from "~/features/connections/use-bot-names";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { needsAttention, useConnectionsStore } from "~/state/connections-store";
import { showAddConnection, showConnection } from "~/state/settings-store";

function AddButton() {
  return (
    <Button size="sm" variant="outline" onClick={() => showAddConnection(true)}>
      <PlusIcon />
      Add
    </Button>
  );
}

function ConnectionGroup({ label, connections }: { label: string; connections: Connection[] }) {
  const names = useBotNames();
  return (
    <SettingsGroup label={label}>
      {connections.map((connection) => (
        <ConnectionRow
          key={connection.id}
          connection={connection}
          bots={botNames(connection, names)}
          onOpen={() => showConnection(connection.id)}
        />
      ))}
    </SettingsGroup>
  );
}

export function ConnectionList() {
  const connections = useConnectionsStore((state) => state.connections);
  const attention = connections.filter(needsAttention);
  const healthy = connections.filter((connection) => !needsAttention(connection));

  if (connections.length === 0) {
    return (
      <Empty size="compact">
        <EmptyMedia variant="icon">
          <PlugIcon />
        </EmptyMedia>
        <EmptyTitle>No connections yet</EmptyTitle>
        <AddButton />
      </Empty>
    );
  }

  return (
    <>
      {attention.length > 0 ? (
        <SettingsSection title="Needs attention">
          <ConnectionGroup label="Needs attention" connections={attention} />
        </SettingsSection>
      ) : null}
      <SettingsSection title="Connections" action={<AddButton />}>
        {healthy.length > 0 ? <ConnectionGroup label="Connections" connections={healthy} /> : null}
      </SettingsSection>
    </>
  );
}
