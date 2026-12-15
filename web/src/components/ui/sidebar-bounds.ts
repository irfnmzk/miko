export const sidebarDefaultWidth = 256;
export const sidebarMinWidth = 240;
const sidebarMaxWidthLimit = 420;
const sidebarMaxWidthFraction = 0.4;
export const sidebarKeyboardStep = 16;

export function sidebarMaxWidth(viewportWidth: number): number {
  const fractionCap = Math.floor(viewportWidth * sidebarMaxWidthFraction);
  return Math.max(sidebarMinWidth, Math.min(sidebarMaxWidthLimit, fractionCap));
}

export function keyboardResizeStep(key: string): number {
  if (key === "ArrowRight") return sidebarKeyboardStep;
  if (key === "ArrowLeft") return -sidebarKeyboardStep;
  return 0;
}
