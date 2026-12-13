import { isModShortcut, modShortcutLabel, platformIsMac } from "~/lib/mod-shortcut";

const wordBackward = "\u001bb";
const wordForward = "\u001bf";
const lineStart = "\u0001";
const lineEnd = "\u0005";
const deleteToLineStart = "\u0015";
const clearScreen = "\u000c";

export type ShortcutEvent = Pick<
  KeyboardEvent,
  "key" | "metaKey" | "ctrlKey" | "shiftKey" | "altKey"
> & { readonly type?: string };

export function isTerminalToggleShortcut(event: ShortcutEvent, mac: boolean): boolean {
  return isModShortcut(event, "j", mac);
}

export function terminalToggleShortcutLabel(mac: boolean): string {
  return modShortcutLabel("j", mac);
}

function isKeyDown(event: ShortcutEvent): boolean {
  return event.type === undefined || event.type === "keydown";
}

export function terminalNavigationShortcutData(
  event: ShortcutEvent,
  platform = navigator.platform,
): string | null {
  if (!isKeyDown(event) || event.shiftKey) return null;
  const key = event.key.toLowerCase();
  if (key !== "arrowleft" && key !== "arrowright") return null;
  const moveWord = key === "arrowleft" ? wordBackward : wordForward;
  const moveLine = key === "arrowleft" ? lineStart : lineEnd;
  const onlyAlt = event.altKey && !event.metaKey && !event.ctrlKey;
  if (onlyAlt) return moveWord;
  const onlyMeta = event.metaKey && !event.altKey && !event.ctrlKey;
  if (onlyMeta && platformIsMac(platform)) return moveLine;
  return null;
}

export function terminalDeleteShortcutData(
  event: ShortcutEvent,
  platform = navigator.platform,
): string | null {
  if (!isKeyDown(event) || !platformIsMac(platform)) return null;
  if (event.key.toLowerCase() !== "backspace") return null;
  const onlyMeta = event.metaKey && !event.ctrlKey && !event.altKey && !event.shiftKey;
  return onlyMeta ? deleteToLineStart : null;
}

export function terminalClearShortcutData(
  event: ShortcutEvent,
  platform = navigator.platform,
): string | null {
  if (!isKeyDown(event)) return null;
  const key = event.key.toLowerCase();
  const plainModifiers = !event.altKey && !event.shiftKey;
  if (key === "l" && event.ctrlKey && !event.metaKey && plainModifiers) return clearScreen;
  const macClear =
    platformIsMac(platform) && key === "k" && event.metaKey && !event.ctrlKey && plainModifiers;
  return macClear ? clearScreen : null;
}
