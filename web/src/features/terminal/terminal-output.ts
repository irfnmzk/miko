import type { GhosttyTerminalSurface } from "~/terminal/ghostty/surface";

const maximumComparedSelectionCells = 3_000;

type OutputTarget = Pick<
  GhosttyTerminalSurface,
  "resetAndWrite" | "write" | "getSelection" | "getSelectionCellCount" | "clearSelection"
>;

export function writeTerminalOutput(
  terminal: OutputTarget,
  text: string,
  replacesScreen: boolean,
): void {
  const cells = terminal.getSelectionCellCount();
  const compared = cells <= maximumComparedSelectionCells;
  const selection = cells > 0 && compared ? terminal.getSelection() : "";
  if (replacesScreen) terminal.resetAndWrite(text);
  else terminal.write(text);
  if (!compared || (cells > 0 && terminal.getSelection() !== selection)) {
    terminal.clearSelection({ source: "output" });
  }
}
