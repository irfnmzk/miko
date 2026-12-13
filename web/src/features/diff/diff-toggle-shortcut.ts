import { isModShortcut, modShortcutLabel, type ShortcutKeys } from "~/lib/mod-shortcut";

export function isDiffToggleShortcut(event: ShortcutKeys, mac: boolean): boolean {
  return isModShortcut(event, "d", mac);
}

export function diffToggleShortcutLabel(mac: boolean): string {
  return modShortcutLabel("d", mac);
}
