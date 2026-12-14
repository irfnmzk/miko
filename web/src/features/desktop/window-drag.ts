export type PressOnPage = {
  button: number;
  clientY: number;
  topbarHeight: number;
  onControl: boolean;
  inPopup: boolean;
  inDragRegion: boolean;
};

export const controlSelector =
  'button, a, input, textarea, select, label, [role="button"], [role="tab"], [role="menuitem"], [role="switch"], [contenteditable="true"], [data-no-window-drag]';

export const popupSelector =
  '[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"], [role="tooltip"]';

export const dragRegionSelector = "[data-window-drag]";

export function isTitlebarPress(press: PressOnPage): boolean {
  if (press.button !== 0 || press.onControl) return false;
  if (press.inDragRegion) return true;
  return press.clientY <= press.topbarHeight && !press.inPopup;
}

export const dragThreshold = 3;

export type Point = { x: number; y: number };

export function movedEnoughToDrag(start: Point, current: Point): boolean {
  return Math.hypot(current.x - start.x, current.y - start.y) >= dragThreshold;
}
