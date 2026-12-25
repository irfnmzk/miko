import type { Bot, BotMove, Computer } from "~/api/types";
import { ComputerReleased, MoveCopying, MoveFailed } from "~/api/types";
import { formatBytes } from "~/lib/byte-size";

const ComputerBuiltInId = "built-in";

export const noComputerValue = "";

export function choosableComputers(computers: Computer[], ownerId: string): Computer[] {
  return computers.filter(
    (computer) => computer.ownerId === ownerId && computer.status !== ComputerReleased,
  );
}

export function computerName(computers: Computer[], computerId: string | null): string {
  return computers.find((computer) => computer.id === computerId)?.name ?? "another computer";
}

export function isOnThisMachine(computer: Computer | undefined): boolean {
  return computer?.machineId === "local";
}

export function moveProgressText(move: BotMove, computers: Computer[]): string {
  const name =
    computers.find((computer) => computer.id === move.computerId)?.name ?? "the new computer";
  if (move.step === MoveCopying) return `Moving to ${name}. ${copyProgressText(move)}`;
  return `Moving to ${name}: setting it up. The first time downloads its image and can take a few minutes.`;
}

function copyProgressText(move: BotMove): string {
  if (move.copiedBytes <= 0) return "Copying the home folder.";
  const copied = formatBytes(move.copiedBytes);
  if (move.totalBytes <= 0) return `Copying the home folder: ${copied}`;
  const total = formatBytes(Math.max(move.copiedBytes, move.totalBytes));
  return `Copying the home folder: ${copied} of ${total}`;
}

export function isMoving(bot: Bot): boolean {
  return bot.move !== undefined && bot.move.step !== MoveFailed;
}

export function movingPlaceholder(bot: Bot): string | null {
  return isMoving(bot) ? `${bot.name} is moving to another computer…` : null;
}

export function computerChipText(bot: Bot, computers: Computer[], notSetUp = false): string {
  const nameOf = (computerId: string) =>
    computers.find((computer) => computer.id === computerId)?.name ?? null;
  if (bot.move !== undefined && isMoving(bot)) {
    return `Moving to ${nameOf(bot.move.computerId) ?? "another computer"}…`;
  }
  const current = nameOf(bot.computerId);
  if (current === null) return "No computer";
  if (notSetUp) return `${current} · not set up`;
  return current;
}

export function isOnUnreadyBuiltIn(bot: Bot, builtInReady: boolean | null): boolean {
  return builtInReady === false && bot.computerId === ComputerBuiltInId;
}
