import type { DeviceState } from "~/state/device-store";

type MessageHandler = { send: (message: string) => void };

export type WindowAction =
  | "minimise"
  | "toggle-maximise"
  | "close"
  | "report-state"
  | "device-on"
  | "device-off"
  | "leave-server";

export const desktopMessages = {
  runtimeReady: "wails:runtime:ready",
  drag: "wails:drag",
} as const;

export const windowKeyEvent = "miko:window-key";
export const windowStateEvent = "miko:window-state";
export const deviceStateEvent = "miko:device-state";

export function resizeMessage(edge: string): string {
  return `wails:resize:${edge}-resize`;
}

export function windowActionMessage(key: string, action: WindowAction, payload = ""): string {
  const message = `miko:window:${key}:${action}`;
  return payload === "" ? message : `${message}:${payload}`;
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

export function sendWindowAction(action: WindowAction, payload = ""): void {
  if (windowKey === null) return;
  sendToDesktop(windowActionMessage(windowKey, action, payload));
}

function textOf(value: unknown, name: string): string | null {
  const property = propertyOf(value, name);
  return typeof property === "string" ? property : null;
}

export function readDeviceState(detail: unknown): DeviceState | null {
  const mode = textOf(detail, "mode");
  const server = textOf(detail, "server");
  const name = textOf(detail, "name");
  const hostKey = textOf(detail, "hostKey");
  const computerId = textOf(detail, "computerId");
  const connected = propertyOf(detail, "connected");
  const runtimeChecked = propertyOf(detail, "runtimeChecked");
  const runtimeProblem = textOf(detail, "runtimeProblem");
  if (mode === null || server === null || name === null || hostKey === null) return null;
  if (computerId === null || typeof connected !== "boolean") return null;
  if (typeof runtimeChecked !== "boolean" || runtimeProblem === null) return null;
  return { mode, server, name, hostKey, computerId, connected, runtimeChecked, runtimeProblem };
}

export function encodeDeviceLink(link: {
  computerId: string;
  token: string;
  serverKey: string;
}): string {
  const bytes = new TextEncoder().encode(JSON.stringify(link));
  const text = Array.from(bytes, (byte) => String.fromCharCode(byte)).join("");
  return btoa(text).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
}
