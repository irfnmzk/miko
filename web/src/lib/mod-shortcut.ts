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

export function isModShortcut(event: ShortcutKeys, key: string, mac: boolean): boolean {
  if (event.key.toLowerCase() !== key || event.shiftKey || event.altKey) return false;
  return mac ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey;
}

export function modShortcutLabel(key: string, mac: boolean): string {
  return mac ? `⌘${key.toUpperCase()}` : `Ctrl+${key.toUpperCase()}`;
}
