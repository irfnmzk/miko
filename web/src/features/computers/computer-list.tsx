import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { ComputerRow } from "~/features/computers/computer-row";
import { ThisDeviceRow } from "~/features/computers/this-device-row";
import { botNamesOn } from "~/features/computers/computer-text";
import { useBotNames } from "~/features/connections/use-bot-names";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { useComputersStore } from "~/state/computers-store";
import { showAddComputer } from "~/state/settings-store";

export function ComputerList() {
  const computers = useComputersStore((state) => state.computers);
  const names = useBotNames();

  return (
    <SettingsSection
      title="Computers"
      action={
        <Button size="sm" variant="outline" onClick={() => showAddComputer(true)}>
          <PlusIcon />
          Add
        </Button>
      }
    >
      <p className="text-sm text-muted-foreground">
        Each bot works on one computer. Bots keep their soul, memory and job when they move; files
        and browser logins stay on the old computer.
      </p>
      <ThisDeviceRow />
      {computers.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          No computers yet. Add one over SSH, or use your desktop app as one.
        </p>
      ) : (
        <SettingsGroup label="Computers">
          {computers.map((computer) => (
            <ComputerRow key={computer.id} computer={computer} bots={botNamesOn(computer, names)} />
          ))}
        </SettingsGroup>
      )}
    </SettingsSection>
  );
}
