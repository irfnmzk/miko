import type { Bot, Computer, Machine } from "~/api/types";
import {
  ComputerActive,
  ComputerArchived,
  ComputerOffline,
  ComputerOnline,
  ComputerReleased,
  ComputerWaiting,
} from "~/api/types";
import { limitsText } from "~/features/computers/machine-text";

export function botsOn(computer: Computer, bots: Bot[]): Bot[] {
  const byId = new Map(bots.map((bot) => [bot.id, bot]));
  return computer.botIds
    .map((botId) => byId.get(botId))
    .filter((bot): bot is Bot => bot !== undefined);
}

const statusTexts: Record<string, string> = {
  [ComputerActive]: "Active",
  [ComputerReleased]: "Released",
  [ComputerWaiting]: "Waiting to join",
  [ComputerOnline]: "Online",
  [ComputerOffline]: "Offline",
  [ComputerArchived]: "Archived",
};

export function computerStatusText(computer: Computer): string {
  const text = statusTexts[computer.status] ?? computer.status;
  return computer.outdated ? `${text} · image outdated` : text;
}

export function computerSize(computer: Computer): string {
  if (computer.pc) return "No container, no limits";
  return limitsText(computer.cpus, computer.memoryMb);
}

export function botCountText(count: number): string {
  if (count === 0) return "No bots";
  return count === 1 ? "1 bot" : `${count} bots`;
}

export function computerDetails(computer: Computer, myId: string, ownerName: string): string {
  const size = computerSize(computer);
  if (computer.ownerId === myId || computer.ownerId === "") {
    return computer.botIds.length === 0 ? `${size} · No bots` : size;
  }
  return `${ownerName}'s · ${size} · ${botCountText(computer.botIds.length)}`;
}

export function canResize(computer: Computer): boolean {
  return (
    !computer.standalone &&
    !computer.pc &&
    computer.status !== ComputerReleased &&
    computer.status !== ComputerArchived
  );
}

export const thisPCId = "this-pc";

export function canDelete(computer: Computer): boolean {
  return computer.id !== thisPCId;
}

export function canJoinAgain(computer: Computer): boolean {
  return computer.standalone && computer.status !== ComputerOnline;
}

export interface ComputerGroup {
  id: string;
  label: string;
  computers: Computer[];
}

export function groupByMachine(machines: Machine[], computers: Computer[]): ComputerGroup[] {
  const pcs = computers.filter((computer) => computer.pc);
  const onMachines: ComputerGroup[] = machines.map((machine) => ({
    id: machine.id,
    label: `On ${machine.name}`,
    computers: computers.filter((computer) => computer.machineId === machine.id),
  }));
  const groups = [{ id: "pcs", label: "PCs", computers: pcs }, ...onMachines];
  const standalone = computers.filter((computer) => computer.standalone);
  groups.push({ id: "standalone", label: "Standalone", computers: standalone });
  return groups.filter((group) => group.computers.length > 0);
}
