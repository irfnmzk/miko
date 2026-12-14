const controlKeysym = 0xffe3;
const superKeysym = 0xffeb;
const metaKeysym = 0xffe7;
const letterVKeysym = 0x76;

export interface PasteKey {
  keysym: number;
  code: string;
  down: boolean;
}

export const pasteKeys: PasteKey[] = [
  { keysym: superKeysym, code: "MetaLeft", down: false },
  { keysym: metaKeysym, code: "MetaLeft", down: false },
  { keysym: controlKeysym, code: "ControlLeft", down: true },
  { keysym: letterVKeysym, code: "KeyV", down: true },
  { keysym: letterVKeysym, code: "KeyV", down: false },
  { keysym: controlKeysym, code: "ControlLeft", down: false },
];

export function isPasteShortcut(event: {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
}): boolean {
  return event.key.toLowerCase() === "v" && (event.ctrlKey || event.metaKey) && !event.altKey;
}

export function copiedText(event: Event): string | null {
  if (!(event instanceof CustomEvent)) return null;
  const detail: unknown = event.detail;
  if (typeof detail !== "object" || detail === null || !("text" in detail)) return null;
  return typeof detail.text === "string" ? detail.text : null;
}
