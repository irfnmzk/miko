import type {
  ClipboardEvent,
  KeyboardEvent,
  MouseEvent as ReactMouseEvent,
  WheelEvent,
} from "react";
import { useRef } from "react";

import type { BrowserInput } from "~/api/types";
import {
  heldButtonName,
  isPasteShortcut,
  keyInput,
  modifierBits,
  type MouseEventName,
  mouseInput,
  type PageSize,
  pagePointAt,
  pressedButtonName,
  textInput,
  wheelInput,
  wheelPixels,
} from "~/features/computer/browser-input";
import type { BrowserFrame } from "~/features/computer/browser-state";

const noPage: PageSize = { width: 0, height: 0 };

export function useBrowserPageInput(
  frame: BrowserFrame | null,
  send: (input: BrowserInput) => void,
) {
  const pageRef = useRef<HTMLDivElement | null>(null);
  const page = frame ?? noPage;

  function pointOf(event: { clientX: number; clientY: number }) {
    const element = pageRef.current;
    if (element === null) return null;
    return pagePointAt(event.clientX, event.clientY, element.getBoundingClientRect(), page);
  }

  function sendMouse(name: MouseEventName, event: ReactMouseEvent, button: string) {
    const point = pointOf(event);
    if (point === null) return;
    const clickCount = name === "mouseMoved" ? 0 : Math.max(event.detail, 1);
    send(mouseInput(name, point, button, clickCount, modifierBits(event)));
  }

  function onMouseDown(event: ReactMouseEvent) {
    event.preventDefault();
    pageRef.current?.focus();
    sendMouse("mousePressed", event, pressedButtonName(event.button));
  }

  function onMouseUp(event: ReactMouseEvent) {
    sendMouse("mouseReleased", event, pressedButtonName(event.button));
  }

  function onMouseMove(event: ReactMouseEvent) {
    sendMouse("mouseMoved", event, heldButtonName(event.buttons));
  }

  function onWheel(event: WheelEvent) {
    const point = pointOf(event);
    if (point === null) return;
    const deltaX = wheelPixels(event.deltaX, event.deltaMode, page.height);
    const deltaY = wheelPixels(event.deltaY, event.deltaMode, page.height);
    send(wheelInput(point, deltaX, deltaY));
  }

  function sendKey(name: "keyDown" | "keyUp", event: KeyboardEvent) {
    if (isPasteShortcut(event)) return;
    event.preventDefault();
    event.stopPropagation();
    send(keyInput(name, event));
  }

  function onPaste(event: ClipboardEvent) {
    const text = event.clipboardData.getData("text/plain");
    event.preventDefault();
    if (text !== "") send(textInput(text));
  }

  return {
    pageRef,
    handlers: {
      onMouseDown,
      onMouseUp,
      onMouseMove,
      onWheel,
      onKeyDown: (event: KeyboardEvent) => sendKey("keyDown", event),
      onKeyUp: (event: KeyboardEvent) => sendKey("keyUp", event),
      onPaste,
      onContextMenu: (event: ReactMouseEvent) => event.preventDefault(),
    },
  };
}
