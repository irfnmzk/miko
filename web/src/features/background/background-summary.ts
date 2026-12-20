import type { BackgroundCommand } from "~/api/types";
import { elapsedMs, formatWorkingTimer } from "~/lib/durations";

export function backgroundCountText(commands: readonly BackgroundCommand[]): string {
  return commands.length === 1 ? "1 background command" : `${commands.length} background commands`;
}

export function longestRunningText(commands: readonly BackgroundCommand[], now: number): string {
  const longest = Math.max(0, ...commands.map((command) => elapsedMs(command.startedAt, now)));
  return formatWorkingTimer(longest);
}

export function commandRunningText(command: BackgroundCommand, now: number): string {
  return formatWorkingTimer(elapsedMs(command.startedAt, now));
}

export function commandTitle(command: BackgroundCommand): string {
  return command.label.trim() === "" ? command.line : command.label;
}
