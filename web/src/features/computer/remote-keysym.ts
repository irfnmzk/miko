const namedKeysyms: Record<string, number> = {
  Enter: 0xff0d,
  Backspace: 0xff08,
  Tab: 0xff09,
  Escape: 0xff1b,
  Delete: 0xffff,
  ArrowLeft: 0xff51,
  ArrowUp: 0xff52,
  ArrowRight: 0xff53,
  ArrowDown: 0xff54,
};

const unicodeKeysymBase = 0x01000000;
const highestLatin1 = 0xff;
const firstPrintable = 0x20;

export function keysymForNamedKey(key: string): number | null {
  return namedKeysyms[key] ?? null;
}

export function keysymForCharacter(character: string): number | null {
  const codePoint = character.codePointAt(0);
  if (codePoint === undefined || codePoint < firstPrintable) return null;
  if (codePoint <= highestLatin1) return codePoint;
  return unicodeKeysymBase + codePoint;
}

export function keysymsForText(text: string): number[] {
  const keysyms: number[] = [];
  for (const character of text) {
    if (character === "\n") {
      keysyms.push(namedKeysyms.Enter ?? 0);
      continue;
    }
    const keysym = keysymForCharacter(character);
    if (keysym !== null) keysyms.push(keysym);
  }
  return keysyms;
}
