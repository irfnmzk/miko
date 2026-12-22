import type { CardCommand } from "~/api/types";

export const commandCardTitle = "Run on your PC";

export function commandCardNote(command: CardCommand): string | undefined {
  if (command.reason === "") return undefined;
  return command.reason.charAt(0).toUpperCase() + command.reason.slice(1);
}
