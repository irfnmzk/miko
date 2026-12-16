import { ArrowRightIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { SettingsGroup } from "~/features/settings/settings-section";
import { useSavedServers } from "~/features/auth/use-saved-servers";

export function SavedServersSection() {
  const saved = useSavedServers();
  if (saved.servers.length === 0) return null;

  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-sm font-medium">Your servers</h2>
      <SettingsGroup label="Your servers">
        {saved.servers.map((server) => (
          <li key={server.origin} className="flex min-w-0 items-center gap-3 px-4 py-3">
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-sm font-medium text-foreground">{server.host}</span>
              <span className="truncate text-xs text-muted-foreground">{server.origin}</span>
            </span>
            <Button size="sm" variant="outline" onClick={() => saved.open(server.origin)}>
              Open
              <ArrowRightIcon />
            </Button>
          </li>
        ))}
      </SettingsGroup>
    </section>
  );
}
