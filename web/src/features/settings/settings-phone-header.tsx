import { ChevronLeftIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { phoneHeading } from "~/features/settings/settings-breadcrumb";
import { SettingsCloseButton } from "~/features/settings/settings-close-button";
import { useConnectionsStore } from "~/state/connections-store";
import { showConnection, showSettingsList, useSettingsStore } from "~/state/settings-store";

export function SettingsPhoneHeader() {
  const section = useSettingsStore((state) => state.section);
  const connectionId = useSettingsStore((state) => state.connectionId);
  const connection = useConnectionsStore((state) =>
    state.connections.find((each) => each.id === connectionId),
  );
  const heading = phoneHeading(section, connection);

  return (
    <header className="relative flex h-12 shrink-0 items-center gap-2 border-b ps-1 pe-2">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        className="z-10 text-muted-foreground"
        onClick={() => (heading.backTo === "list" ? showSettingsList() : showConnection(null))}
      >
        <ChevronLeftIcon />
        {heading.backLabel}
      </Button>
      <h1 className="pointer-events-none absolute inset-x-24 truncate text-center text-base font-semibold">
        {heading.title}
      </h1>
      <SettingsCloseButton />
    </header>
  );
}
