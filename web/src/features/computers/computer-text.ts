import type { Bot, Computer } from "~/api/types";
import {
  ComputerActive,
  ComputerArchived,
  ComputerAsleep,
  ComputerOffline,
  ComputerOnline,
  ComputerReleased,
  ComputerStarting,
  ComputerWaiting,
} from "~/api/types";
import { cloudMachineId, limitsText } from "~/features/computers/machine-text";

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
  [ComputerAsleep]: "Asleep",
  [ComputerStarting]: "Waking up",
};

export function computerStatusText(computer: Computer): string {
  if (computer.status === ComputerStarting && computer.step) return computer.step.replace(/…$/, "");
  const text = statusTexts[computer.status] ?? computer.status;
  return computer.outdated ? `${text} · image outdated` : text;
}

export function computerSize(computer: Computer): string {
  if (computer.pc) return "No limits";
  if (computer.machineId === cloudMachineId) return "Kiro sandbox";
  return `Container · ${limitsText(computer.cpus, computer.memoryMb)}`;
}

export function botCountText(count: number): string {
  if (count === 0) return "No bots";
  return count === 1 ? "1 bot" : `${count} bots`;
}

export function isMine(computer: Computer, myId: string): boolean {
  return computer.ownerId === myId || computer.ownerId === "";
}

export function computerDetails(computer: Computer, myId: string): string {
  const size = computerSize(computer);
  if (isMine(computer, myId)) {
    return computer.botIds.length === 0 ? `${size} · No bots` : size;
  }
  return `${size} · ${botCountText(computer.botIds.length)}`;
}

export function needsImageUpdate(computer: Computer): boolean {
  return computer.standalone && computer.outdated;
}

export function canResize(computer: Computer): boolean {
  return (
    !computer.standalone &&
    !computer.pc &&
    computer.machineId !== cloudMachineId &&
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
