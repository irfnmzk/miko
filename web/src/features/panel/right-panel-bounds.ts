export const rightPanelMinWidth = 360;
const rightPanelMaxWidthFraction = 0.7;
const rightPanelDefaultWidthFraction = 0.62;
const chatColumnMinWidth = 360;

export function rightPanelDefaultWidth(viewportWidth: number): number {
  return Math.max(rightPanelMinWidth, Math.floor(viewportWidth * rightPanelDefaultWidthFraction));
}

export function rightPanelMaxWidth(viewportWidth: number, rowWidth?: number): number {
  const fractionCap = Math.floor(viewportWidth * rightPanelMaxWidthFraction);
  const rowCap = rowWidth === undefined ? Infinity : Math.floor(rowWidth) - chatColumnMinWidth;
  return Math.max(rightPanelMinWidth, Math.min(fractionCap, rowCap));
}
