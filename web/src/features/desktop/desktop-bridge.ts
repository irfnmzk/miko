import type { AvailableUpdate, DeviceState, UpdatedBy } from "~/state/device-store";

type MessageHandler = { send: (message: string) => void };

export type WindowAction =
  | "minimise"
  | "toggle-maximise"
  | "close"
  | "report-state"
  | "leave-server"
  | "add-server"
  | "install-update";

export type TargetedWindowAction = "switch" | "forget" | "register-pc" | "open-url" | "notify";

export const thisComputerTarget = "local";

export const desktopMessages = {
  runtimeReady: "wails:runtime:ready",
  drag: "wails:drag",
} as const;

export const windowKeyEvent = "miko:window-key";
export const windowStateEvent = "miko:window-state";
export const deviceStateEvent = "miko:device-state";
export const openPathEvent = "miko:open-path";

export function resizeMessage(edge: string): string {
  return `wails:resize:${edge}-resize`;
}

function windowMessagePrefix(key: string): string {
  return `miko:window:${key}:`;
}

export function windowActionMessage(key: string, action: WindowAction): string {
  return `${windowMessagePrefix(key)}${action}`;
}

export function targetedWindowActionMessage(
  key: string,
  action: TargetedWindowAction,
  target: string,
): string {
  return `${windowMessagePrefix(key)}${action}:${target}`;
}

function propertyOf(value: unknown, name: string): unknown {
  if (typeof value !== "object" || value === null) return undefined;
  const property: unknown = Reflect.get(value, name);
  return property;
}

function handlerOn(target: unknown): MessageHandler | null {
  const postMessage = propertyOf(target, "postMessage");
  if (typeof postMessage !== "function") return null;
  return { send: (message) => Reflect.apply(postMessage, target, [message]) };
}

export function findDesktopHandler(scope: unknown): MessageHandler | null {
  const webkit = propertyOf(propertyOf(propertyOf(scope, "webkit"), "messageHandlers"), "external");
  const webview2 = propertyOf(propertyOf(scope, "chrome"), "webview");
  return handlerOn(webkit) ?? handlerOn(webview2);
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

export function sendTargetedWindowAction(action: TargetedWindowAction, target: string): void {
  if (windowKey === null) return;
  sendToDesktop(targetedWindowActionMessage(windowKey, action, target));
}

function textOf(value: unknown, name: string): string | null {
  const property = propertyOf(value, name);
  return typeof property === "string" ? property : null;
}

function stringsOf(value: unknown, name: string): string[] {
  const property = propertyOf(value, name);
  if (!Array.isArray(property)) return [];
  return property.filter((entry): entry is string => typeof entry === "string");
}

function updateOf(detail: unknown): AvailableUpdate | null {
  const update = propertyOf(detail, "update");
  const version = textOf(update, "version");
  const page = textOf(update, "page");
  if (version === null || page === null || !page.startsWith("https://")) return null;
  const download = textOf(update, "download");
  return {
    version,
    page,
    download: download?.startsWith("https://") ? download : null,
    updatedBy: updatedByOf(textOf(update, "updatedBy")),
    updating: textOf(update, "progress") === "updating",
    problem: textOf(update, "problem"),
  };
}

function updatedByOf(value: string | null): UpdatedBy | null {
  return value === "app" || value === "system" ? value : null;
}

export function readDeviceState(detail: unknown): DeviceState | null {
  const mode = textOf(detail, "mode");
  const server = textOf(detail, "server");
  if (mode === null || server === null) return null;
  return {
    mode,
    server,
    servers: stringsOf(detail, "servers"),
    appVersion: textOf(detail, "appVersion"),
    update: updateOf(detail),
    pcs: stringsOf(detail, "pcs"),
  };
}
