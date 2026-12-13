export const explorerMinWidth = 160;
export const explorerDefaultWidth = 200;
const explorerMaxWidth = 560;
const fileContentMinWidth = 256;

export function explorerMaxWidthFor(rowWidth: number): number {
  return Math.max(explorerMinWidth, Math.min(explorerMaxWidth, rowWidth - fileContentMinWidth));
}

export function explorerWidthForKey(
  key: string,
  width: number,
  bounds: { min: number; max: number },
): number | null {
  if (key === "ArrowLeft") return width + 16;
  if (key === "ArrowRight") return width - 16;
  if (key === "Home") return bounds.min;
  if (key === "End") return bounds.max;
  return null;
}
