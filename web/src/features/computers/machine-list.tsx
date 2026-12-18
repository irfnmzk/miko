import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { MachineRow } from "~/features/computers/machine-row";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { useComputersStore } from "~/state/computers-store";
import { useHosting, useIsOwner } from "~/state/me-store";
import { showAddMachine } from "~/state/settings-store";

export function MachineList() {
  const machines = useComputersStore((state) => state.machines);
  const owner = useIsOwner();
  const standalone = useHosting().standaloneComputers;

  return (
    <SettingsSection
      title="Machines"
      action={
        owner ? (
          <Button size="sm" variant="outline" onClick={() => showAddMachine(true)}>
            <PlusIcon />
            Add machine
          </Button>
        ) : undefined
      }
    >
      <p className="text-sm text-muted-foreground">
        {owner
          ? "Hosts that run your bots' computers with Docker or Podman."
          : "Hosts that run everyone's computers. The workspace owner manages them."}
      </p>
      {machines.length === 0 ? (
        <p className="text-sm text-muted-foreground">{emptyMachinesText(owner, standalone)}</p>
      ) : (
        <SettingsGroup label="Machines">
          {machines.map((machine) => (
            <MachineRow key={machine.id} machine={machine} manage={owner} />
          ))}
        </SettingsGroup>
      )}
    </SettingsSection>
  );
}

function emptyMachinesText(owner: boolean, standalone: boolean): string {
  if (owner && standalone)
    return "No machines yet. Add one over SSH, or add a standalone computer below.";
  if (owner) return "No machines yet. Add one over SSH.";
  if (standalone) return "No machines yet. Add a standalone computer below.";
  return "No machines yet.";
}
