import type { BrowserInput } from "~/api/types";
import {
  BrowserInputKey,
  BrowserInputMouse,
  BrowserInputText,
  BrowserInputWheel,
} from "~/api/types";

export interface Box {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface PageSize {
  width: number;
  height: number;
}

export interface PagePoint {
  x: number;
  y: number;
}

export interface ModifierKeys {
  altKey: boolean;
  ctrlKey: boolean;
  metaKey: boolean;
  shiftKey: boolean;
}

export interface KeyPress extends ModifierKeys {
  key: string;
  code: string;
}

export type MouseEventName = "mousePressed" | "mouseReleased" | "mouseMoved";

const altBit = 1;
const ctrlBit = 2;
const metaBit = 4;
const shiftBit = 8;
const lineHeightPx = 16;
const pageDeltaMode = 2;
const lineDeltaMode = 1;
const namedKeyPattern = /^[A-Z][A-Za-z0-9]+$/;

export function pagePointAt(clientX: number, clientY: number, box: Box, page: PageSize) {
  if (page.width <= 0 || page.height <= 0 || box.width <= 0 || box.height <= 0) return null;
  const scale = Math.min(box.width / page.width, box.height / page.height);
  const offsetX = (box.width - page.width * scale) / 2;
  const offsetY = (box.height - page.height * scale) / 2;
  const x = (clientX - box.left - offsetX) / scale;
  const y = (clientY - box.top - offsetY) / scale;
  if (x < 0 || y < 0 || x > page.width || y > page.height) return null;
  return { x, y };
}

export function modifierBits(keys: ModifierKeys): number {
  let bits = 0;
  if (keys.altKey) bits |= altBit;
  if (keys.ctrlKey) bits |= ctrlBit;
  if (keys.metaKey) bits |= metaBit;
  if (keys.shiftKey) bits |= shiftBit;
  return bits;
}

const buttonNames = ["left", "middle", "right"];

export function pressedButtonName(button: number): string {
  return buttonNames[button] ?? "none";
}

export function heldButtonName(buttons: number): string {
  if (buttons & 1) return "left";
  if (buttons & 4) return "middle";
  if (buttons & 2) return "right";
  return "none";
}

export function mouseInput(
  event: MouseEventName,
  point: PagePoint,
  button: string,
  clickCount: number,
  modifiers: number,
): BrowserInput {
  return { type: BrowserInputMouse, event, x: point.x, y: point.y, button, clickCount, modifiers };
}

export function wheelPixels(delta: number, deltaMode: number, pageHeight: number): number {
  if (deltaMode === lineDeltaMode) return delta * lineHeightPx;
  if (deltaMode === pageDeltaMode) return delta * pageHeight;
  return delta;
}

export function wheelInput(point: PagePoint, deltaX: number, deltaY: number): BrowserInput {
  return { type: BrowserInputWheel, x: point.x, y: point.y, deltaX, deltaY };
}

function typedText(press: KeyPress): string {
  if (press.ctrlKey || press.metaKey) return "";
  if (press.key === "Enter") return "\r";
  return namedKeyPattern.test(press.key) ? "" : press.key;
}

export function keyInput(event: "keyDown" | "keyUp", press: KeyPress): BrowserInput {
  return {
    type: BrowserInputKey,
    event,
    key: press.key,
    code: press.code,
    text: event === "keyDown" ? typedText(press) : "",
    modifiers: modifierBits(press),
  };
}

export function isPasteShortcut(press: KeyPress): boolean {
  return (press.ctrlKey || press.metaKey) && press.key.toLowerCase() === "v";
}

export function textInput(text: string): BrowserInput {
  return { type: BrowserInputText, text };
}
