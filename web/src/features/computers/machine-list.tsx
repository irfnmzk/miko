import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MachineRow } from "~/features/computers/machine-row";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { useComputersStore } from "~/state/computers-store";
import { showAddMachine } from "~/state/settings-store";

export function MachineList() {
  const machines = useComputersStore((state) => state.machines);

  return (
    <SettingsSection
      title="Machines"
      action={
        <Button size="sm" variant="outline" onClick={() => showAddMachine(true)}>
          <PlusIcon />
          Add machine
        </Button>
      }
    >
      <p className="text-sm text-muted-foreground">
        Hosts that run your bots' computers with Docker or Podman.
      </p>
      {machines.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          No machines yet. Add one over SSH, or add a standalone computer below.
        </p>
      ) : (
        <SettingsGroup label="Machines">
          {machines.map((machine) => (
            <MachineRow key={machine.id} machine={machine} />
          ))}
        </SettingsGroup>
      )}
    </SettingsSection>
  );
}
