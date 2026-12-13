export interface ShortcutKeys {
  key: string;
  metaKey: boolean;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
}

export function platformIsMac(platform: string): boolean {
  return /mac|iphone|ipad/i.test(platform);
}

export function isDiffToggleShortcut(event: ShortcutKeys, mac: boolean): boolean {
  if (event.key.toLowerCase() !== "d" || event.shiftKey || event.altKey) return false;
  return mac ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey;
}

export function diffToggleShortcutLabel(mac: boolean): string {
  return mac ? "⌘D" : "Ctrl+D";
}
