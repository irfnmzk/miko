import type { Computer, Machine, Member } from "~/api/types";
import { isMine } from "~/features/computers/computer-text";
import { memberName } from "~/features/members/member-names";

export interface ComputerGroup {
  id: string;
  label: string;
  description: string;
  machine: Machine | null;
  computers: Computer[];
}

export const pcsDescription = "Bots run straight on the person's own PC, with no container.";
export const standaloneDescription = "Containers on other hosts that dial in to miko.";

export function sortMineFirst(
  computers: Computer[],
  myId: string,
  members: readonly Member[],
): Computer[] {
  const ownerRank = (computer: Computer) =>
    isMine(computer, myId) ? "" : memberName(members, computer.ownerId).toLowerCase();
  return computers.toSorted(
    (first, second) =>
      ownerRank(first).localeCompare(ownerRank(second)) || first.name.localeCompare(second.name),
  );
}

export function groupComputers(
  machines: Machine[],
  computers: Computer[],
  myId: string,
  members: readonly Member[],
): ComputerGroup[] {
  const sorted = (wanted: Computer[]) => sortMineFirst(wanted, myId, members);
  const pcs: ComputerGroup = {
    id: "pcs",
    label: "PCs",
    description: pcsDescription,
    machine: null,
    computers: sorted(computers.filter((computer) => computer.pc)),
  };
  const onMachines: ComputerGroup[] = machines.map((machine) => ({
    id: machine.id,
    label: machine.name,
    description: "",
    machine,
    computers: sorted(computers.filter((computer) => computer.machineId === machine.id)),
  }));
  const standalone: ComputerGroup = {
    id: "standalone",
    label: "Standalone",
    description: standaloneDescription,
    machine: null,
    computers: sorted(computers.filter((computer) => computer.standalone)),
  };
  return [pcs, ...onMachines, standalone].filter(
    (group) => group.machine !== null || group.computers.length > 0,
  );
}
