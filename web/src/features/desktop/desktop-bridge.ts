type MessageHandler = { send: (message: string) => void };

export type WindowAction = "minimise" | "toggle-maximise" | "close" | "report-state";

export const desktopMessages = {
  runtimeReady: "wails:runtime:ready",
  drag: "wails:drag",
} as const;

export const windowKeyEvent = "miko:window-key";
export const windowStateEvent = "miko:window-state";

export function resizeMessage(edge: string): string {
  return `wails:resize:${edge}-resize`;
}

export function windowActionMessage(key: string, action: WindowAction): string {
  return `miko:window:${key}:${action}`;
}

function propertyOf(value: unknown, name: string): unknown {
  if (typeof value !== "object" || value === null) return undefined;
  const property: unknown = Reflect.get(value, name);
  return property;
}

export function findDesktopHandler(scope: unknown): MessageHandler | null {
  const external = propertyOf(
    propertyOf(propertyOf(scope, "webkit"), "messageHandlers"),
    "external",
  );
  const postMessage = propertyOf(external, "postMessage");
  if (typeof postMessage !== "function") return null;
  return { send: (message) => Reflect.apply(postMessage, external, [message]) };
}

export function readWindowKey(detail: unknown): string | null {
  const key = propertyOf(detail, "key");
  return typeof key === "string" && key !== "" ? key : null;
}

const desktopHandler = findDesktopHandler(globalThis);
let windowKey: string | null = null;

export function isDesktopWindow(): boolean {
  return desktopHandler !== null;
}

export function sendToDesktop(message: string): void {
  desktopHandler?.send(message);
}

export function rememberWindowKey(key: string): void {
  windowKey = key;
}

export function sendWindowAction(action: WindowAction): void {
  if (windowKey === null) return;
  sendToDesktop(windowActionMessage(windowKey, action));
}
