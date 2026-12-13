import type { GhosttyTerminalSurface } from "~/terminal/ghostty/surface";

export function writeSystemMessage(
  terminal: Pick<GhosttyTerminalSurface, "write">,
  message: string,
): void {
  terminal.write(`\r\n[terminal] ${message}\r\n`);
}
