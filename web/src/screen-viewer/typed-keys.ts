const returnKey = 0xff0d;
const tabKey = 0xff09;
const unicodeKeys = 0x01000000;

export const backspaceKey = 0xff08;

export function keysymOf(character: string): number {
  if (character === "\n") return returnKey;
  if (character === "\t") return tabKey;
  const code = character.codePointAt(0) ?? 0;
  if (code < 0x100) return code;
  return unicodeKeys + code;
}

export interface TypedChange {
  deletions: number;
  text: string;
}

export function typedChange(before: string, after: string): TypedChange {
  if (after.startsWith(before)) return { deletions: 0, text: after.slice(before.length) };
  if (before.startsWith(after)) return { deletions: before.length - after.length, text: "" };
  return { deletions: before.length, text: after };
}
