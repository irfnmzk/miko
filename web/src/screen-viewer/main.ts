import RFB from "@novnc/novnc";

import { KeyboardInput } from "~/screen-viewer/keyboard-input";
import {
  isScreenRequest,
  type ScreenRequest,
  screenProtocols,
  screenSocketUrl,
} from "~/screen-viewer/screen-request";
import { Touchpad } from "~/screen-viewer/touchpad-input";

let current: RFB | null = null;

function element<Kind extends HTMLElement>(id: string, kind: new () => Kind): Kind {
  const found = document.getElementById(id);
  if (!(found instanceof kind)) throw new Error(`The screen page has no #${id}.`);
  return found;
}

const touchpad = new Touchpad(element("pad", HTMLDivElement), () =>
  document.querySelector("#screen canvas"),
);
const keyboard = new KeyboardInput(element("keys", HTMLTextAreaElement), (keysym) =>
  current?.sendKey(keysym, null),
);

function tellApp(state: string): void {
  window.ReactNativeWebView?.postMessage(JSON.stringify({ state }));
}

function start(request: ScreenRequest): void {
  const target = document.getElementById("screen");
  if (target === null) return;
  current?.disconnect();
  const url = screenSocketUrl(location.protocol, location.host, request.botId);
  const screen = new RFB(target, url, { wsProtocols: screenProtocols(request.ticket) });
  screen.scaleViewport = true;
  screen.resizeSession = false;
  screen.viewOnly = !request.control;
  screen.focusOnClick = false;
  screen.addEventListener("connect", () => touchpad.setEnabled(request.control));
  screen.background = "#000";
  screen.addEventListener("connect", () => tellApp("connected"));
  screen.addEventListener("disconnect", () => tellApp("disconnected"));
  current = screen;
}

function setControl(control: boolean): void {
  if (current !== null) current.viewOnly = !control;
  touchpad.setEnabled(control);
  if (!control) keyboard.hide();
}

function hasFlag(data: unknown, name: string): data is Record<string, boolean> {
  return (
    typeof data === "object" &&
    data !== null &&
    name in data &&
    typeof Reflect.get(data, name) === "boolean"
  );
}

function readMessage(data: unknown): unknown {
  if (typeof data !== "string") return data;
  try {
    return JSON.parse(data);
  } catch {
    return null;
  }
}

function handleMessage(event: MessageEvent): void {
  const data = readMessage(event.data);
  if (isScreenRequest(data)) {
    start(data);
    return;
  }
  if (hasFlag(data, "control")) setControl(data.control === true);
  if (hasFlag(data, "keyboard")) {
    if (data.keyboard === true) keyboard.show();
    else keyboard.hide();
  }
}

window.addEventListener("message", handleMessage);
document.addEventListener("message", (event) => {
  if (event instanceof MessageEvent) handleMessage(event);
});
tellApp("ready");
