import { PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { ComputerRow } from "~/features/computers/computer-row";
import { botsOn, groupByMachine } from "~/features/computers/computer-text";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { showAddStandalone, showNewComputer } from "~/state/computer-dialogs-store";
import { useBotsStore } from "~/state/bots-store";
import { useRegisterPC } from "~/features/computers/use-register-pc";
import { useComputersStore } from "~/state/computers-store";
import { useHosting } from "~/state/me-store";

export function ComputerList() {
  const machines = useComputersStore((state) => state.machines);
  const computers = useComputersStore((state) => state.computers);
  const bots = useBotsStore((state) => state.bots);
  const groups = groupByMachine(machines, computers);
  const standalone = useHosting().standaloneComputers;
  const thisPC = useRegisterPC();

  return (
    <SettingsSection
      title="Computers"
      action={
        <div className="flex gap-2">
          {thisPC.allowed ? (
            <Button size="sm" variant="outline" disabled={thisPC.busy} onClick={thisPC.register}>
              Register this PC
            </Button>
          ) : null}
          {standalone ? (
            <Button size="sm" variant="outline" onClick={() => showAddStandalone(true)}>
              Add standalone
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="outline"
            disabled={machines.length === 0}
            onClick={() => showNewComputer(true)}
          >
            <PlusIcon />
            New computer
          </Button>
        </div>
      }
    >
      <p className="text-sm text-muted-foreground">
        Where your bots work: containers with their own CPU and memory, or your own PC.
      </p>
      {thisPC.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {thisPC.error}
        </p>
      ) : null}
      {groups.length === 0 ? (
        <p className="text-sm text-muted-foreground">No computers yet.</p>
      ) : (
        groups.map((group) => (
          <SettingsGroup key={group.id} label={group.label}>
            <li className="px-4 pt-3 pb-2.5 text-label text-muted-foreground">{group.label}</li>
            {group.computers.map((computer) => (
              <ComputerRow key={computer.id} computer={computer} bots={botsOn(computer, bots)} />
            ))}
          </SettingsGroup>
        ))
      )}
    </SettingsSection>
  );
}
