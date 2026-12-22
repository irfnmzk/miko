import type { Bot } from "~/api/types";
import type { ComputerGroup } from "~/features/computers/computer-groups";
import { ComputerGroupHeader } from "~/features/computers/computer-group-header";
import { ComputerRow } from "~/features/computers/computer-row";
import { botsOn } from "~/features/computers/computer-text";
import { MachineRow } from "~/features/computers/machine-row";
import { SettingsGroup } from "~/features/settings/settings-section";

export function ComputerGroupList({
  group,
  bots,
  manageMachines,
  showOwner,
}: {
  group: ComputerGroup;
  bots: Bot[];
  manageMachines: boolean;
  showOwner: boolean;
}) {
  return (
    <SettingsGroup label={group.label}>
      {group.machine ? (
        <MachineRow machine={group.machine} manage={manageMachines} />
      ) : (
        <ComputerGroupHeader label={group.label} description={group.description} />
      )}
      {group.computers.map((computer) => (
        <ComputerRow
          key={computer.id}
          computer={computer}
          bots={botsOn(computer, bots)}
          showOwner={showOwner}
        />
      ))}
      {group.machine && group.computers.length === 0 ? (
        <li className="px-4 py-3 text-xs text-muted-foreground">No computers yet.</li>
      ) : null}
    </SettingsGroup>
  );
}
