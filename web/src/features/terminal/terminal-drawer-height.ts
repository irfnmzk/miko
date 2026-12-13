export const minimumDrawerHeight = 180;
export const defaultDrawerHeight = 280;
const maximumDrawerHeightRatio = 0.75;

export interface DrawerLayout {
  readonly viewportHeight: number;
  readonly chatColumnHeight?: number;
  readonly headerHeight?: number;
  readonly composerHeight?: number;
}

export function terminalDrawerMaxHeight(layout: DrawerLayout): number {
  const windowCap = Math.max(
    minimumDrawerHeight,
    Math.floor(layout.viewportHeight * maximumDrawerHeightRatio),
  );
  if (layout.chatColumnHeight === undefined) return windowCap;
  const roomUnderHeaderAndComposer =
    layout.chatColumnHeight - (layout.headerHeight ?? 0) - (layout.composerHeight ?? 0);
  return Math.min(windowCap, Math.max(0, roomUnderHeaderAndComposer));
}

export function clampDrawerHeight(height: number, maxHeight: number): number {
  const safeHeight = Number.isFinite(height) ? height : defaultDrawerHeight;
  return Math.min(Math.max(Math.round(safeHeight), minimumDrawerHeight), maxHeight);
}

export function readDrawerLayout(column: HTMLElement | null): DrawerLayout {
  const view = column?.ownerDocument.defaultView ?? window;
  const viewportHeight = view.innerHeight;
  if (!column) return { viewportHeight };
  return {
    viewportHeight,
    chatColumnHeight: column.clientHeight,
    headerHeight: column.querySelector<HTMLElement>("[data-chat-header]")?.offsetHeight ?? 0,
  };
}
