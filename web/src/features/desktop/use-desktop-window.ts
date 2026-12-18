import { useEffect } from "react";

import {
  desktopMessages,
  deviceStateEvent,
  isDesktopWindow,
  readDeviceState,
  readWindowKey,
  rememberWindowKey,
  sendTargetedWindowAction,
  sendToDesktop,
  sendWindowAction,
  windowKeyEvent,
} from "~/features/desktop/desktop-bridge";
import {
  controlSelector,
  dragRegionSelector,
  movedEnoughToDrag,
  popupSelector,
  isTitlebarPress,
  type Point,
  type PressOnPage,
} from "~/features/desktop/window-drag";
import { externalLinkAddress } from "~/features/desktop/external-link";
import { replaceDeviceState } from "~/state/device-store";

const fallbackTopbarHeight = 52;

function topbarHeight(): number {
  const value = getComputedStyle(document.documentElement).getPropertyValue(
    "--workspace-topbar-height",
  );
  return Number.parseFloat(value) || fallbackTopbarHeight;
}

function pressFrom(event: MouseEvent): PressOnPage {
  const target = event.target instanceof Element ? event.target : null;
  return {
    button: event.button,
    clientY: event.clientY,
    topbarHeight: topbarHeight(),
    onControl: target?.closest(controlSelector) != null,
    inPopup: target?.closest(popupSelector) != null,
    inDragRegion: target?.closest(dragRegionSelector) != null,
  };
}

function handleWindowKey(event: Event): void {
  if (!(event instanceof CustomEvent)) return;
  const key = readWindowKey(event.detail);
  if (key === null) return;
  rememberWindowKey(key);
  sendWindowAction("report-state");
}

function handleDeviceState(event: Event): void {
  if (!(event instanceof CustomEvent)) return;
  const state = readDeviceState(event.detail);
  if (state !== null) replaceDeviceState(state);
}

function handleLinkClick(event: MouseEvent): void {
  if (event.defaultPrevented || event.button !== 0) return;
  const anchor = event.target instanceof Element ? event.target.closest("a") : null;
  if (anchor === null) return;
  const address = externalLinkAddress(
    anchor.getAttribute("href") ?? "",
    anchor.target,
    window.location.origin,
  );
  if (address === null) return;
  event.preventDefault();
  sendTargetedWindowAction("open-url", address);
}

function handleDoubleClick(event: MouseEvent): void {
  if (!isTitlebarPress(pressFrom(event))) return;
  event.preventDefault();
  sendWindowAction("toggle-maximise");
}

function watchTitlebarDrag(): () => void {
  let pressedAt: Point | null = null;
  const onPress = (event: MouseEvent) => {
    pressedAt = isTitlebarPress(pressFrom(event)) ? { x: event.clientX, y: event.clientY } : null;
    if (pressedAt !== null) event.preventDefault();
  };
  const onMove = (event: MouseEvent) => {
    if (pressedAt === null) return;
    if ((event.buttons & 1) === 0) {
      pressedAt = null;
      return;
    }
    if (!movedEnoughToDrag(pressedAt, { x: event.clientX, y: event.clientY })) return;
    pressedAt = null;
    sendToDesktop(desktopMessages.drag);
  };
  const onRelease = () => {
    pressedAt = null;
  };
  document.addEventListener("mousedown", onPress);
  document.addEventListener("mousemove", onMove);
  document.addEventListener("mouseup", onRelease);
  document.addEventListener("dblclick", handleDoubleClick);
  return () => {
    document.removeEventListener("mousedown", onPress);
    document.removeEventListener("mousemove", onMove);
    document.removeEventListener("mouseup", onRelease);
    document.removeEventListener("dblclick", handleDoubleClick);
  };
}

function attachToDesktopWindow(): () => void {
  const root = document.documentElement;
  root.dataset.desktopWindow = "";
  window.addEventListener(windowKeyEvent, handleWindowKey);
  window.addEventListener(deviceStateEvent, handleDeviceState);
  const stopWatchingDrag = watchTitlebarDrag();
  document.addEventListener("click", handleLinkClick, true);
  sendToDesktop(desktopMessages.runtimeReady);
  return () => {
    window.removeEventListener(windowKeyEvent, handleWindowKey);
    window.removeEventListener(deviceStateEvent, handleDeviceState);
    stopWatchingDrag();
    document.removeEventListener("click", handleLinkClick, true);
    delete root.dataset.desktopWindow;
  };
}

function doNothing(): void {}

export function useDesktopWindow(): void {
  useEffect(() => (isDesktopWindow() ? attachToDesktopWindow() : doNothing), []);
}
