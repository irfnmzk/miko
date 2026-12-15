import { ExternalLinkIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { ConnectionBots } from "~/features/connections/connection-bots";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { ConnectionStatusLabel } from "~/features/connections/connection-status-label";
import { ConnectionToolRow } from "~/features/connections/connection-tool-row";
import { useConnectionDetails } from "~/features/connections/use-connection-details";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function ConnectionDetailsPage({ connectionId }: { connectionId: string }) {
  const page = useConnectionDetails(connectionId);
  const details = page.details;

  if (details === null) {
    return page.error ? (
      <p role="alert" className="text-sm text-destructive-foreground">
        {page.error}
      </p>
    ) : (
      <LoadingState label="Loading connection" />
    );
  }

  return (
    <>
      <div className="flex items-center gap-3 px-3 sm:px-4">
        <ConnectionIcon icon={details.connection.icon} className="size-8" />
        <div className="flex min-w-0 flex-1 flex-col">
          <h2 className="truncate text-base font-semibold">{details.connection.title}</h2>
          <span className="truncate text-xs text-muted-foreground">
            {details.connection.domain}
          </span>
        </div>
        <ConnectionStatusLabel connection={details.connection} />
      </div>
      {page.error ? (
        <p role="alert" className="px-3 text-sm text-destructive-foreground sm:px-4">
          {page.error}
        </p>
      ) : null}
      <SettingsSection title="Bots">
        <ConnectionBots grantedBotIds={details.connection.botIds} onChange={page.changeGrant} />
      </SettingsSection>
      <SettingsSection title="Tools">
        <SettingsGroup label="Tools">
          {details.tools.map((tool) => (
            <ConnectionToolRow
              key={tool.name}
              tool={tool}
              onChange={(rule) => page.changeRule(tool.name, rule)}
            />
          ))}
        </SettingsGroup>
      </SettingsSection>
      <div className="flex flex-wrap items-center gap-2 px-3 sm:px-4">
        <Button variant="outline" size="sm" disabled={page.reconnecting} onClick={page.reconnect}>
          Reconnect
        </Button>
        {details.connection.website ? (
          <Button
            variant="ghost"
            size="sm"
            render={
              <a href={details.connection.website} target="_blank" rel="noopener noreferrer" />
            }
          >
            <ExternalLinkIcon />
            Website
          </Button>
        ) : null}
        <Button variant="destructive-outline" size="sm" className="ms-auto" onClick={page.remove}>
          Remove
        </Button>
      </div>
    </>
  );
}
